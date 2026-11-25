package article

// Google News decoding is based on the MIT-licensed work of Ruslan Gainutdinov
// and SSujitX:
// https://gist.github.com/huksley/bc3cb046157a99cd9d1517b32f91a99e
// https://github.com/SSujitX/google-news-url-decoder
// Copyright (c) 2024 Ruslan Gainutdinov.

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var (
	signaturePattern = regexp.MustCompile(`data-n-a-sg="([^"]+)"`)
	timestampPattern = regexp.MustCompile(`data-n-a-ts="([^"]+)"`)
)

func resolveGoogleNews(client *http.Client, rawURL string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	if parsed.Hostname() != "news.google.com" || !strings.Contains(parsed.Path, "/articles/") {
		return rawURL, nil
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	id := parts[len(parts)-1]
	decoded, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(id, "="))
	if err != nil {
		decoded, err = base64.URLEncoding.DecodeString(id)
		if err != nil {
			return "", fmt.Errorf("decode article ID: %w", err)
		}
	}
	decoded = bytes.TrimPrefix(decoded, []byte{0x08, 0x13, 0x22})
	decoded = bytes.TrimSuffix(decoded, []byte{0xd2, 0x01, 0x00})
	if len(decoded) > 1 {
		length := int(decoded[0])
		offset := 1
		if length >= 0x80 {
			length = int(decoded[1])
			offset = 2
		}
		if length > 0 && offset+length <= len(decoded) {
			candidate := string(decoded[offset : offset+length])
			if strings.HasPrefix(candidate, "http://") || strings.HasPrefix(candidate, "https://") {
				return candidate, nil
			}
		}
	}
	signature, timestamp, err := decodingParams(client, parsed, id)
	if err != nil {
		return "", err
	}
	return batchDecode(client, id, timestamp, signature)
}

func decodingParams(client *http.Client, articleURL *url.URL, id string) (string, string, error) {
	pageURL := *articleURL
	pageURL.Path = "/rss/articles/" + id
	query := pageURL.Query()
	query.Del("oc")
	query.Set("hl", valueOrDefault(query.Get("hl"), "en-US"))
	query.Set("gl", valueOrDefault(query.Get("gl"), "US"))
	query.Set("ceid", valueOrDefault(query.Get("ceid"), "US:en"))
	pageURL.RawQuery = query.Encode()
	splashClient := *client
	splashClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.Hostname() != "news.google.com" || len(via) >= 3 {
			return http.ErrUseLastResponse
		}
		return nil
	}
	resp, err := splashClient.Get(pageURL.String())
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("Google News parameters returned %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", "", err
	}
	signature := signaturePattern.FindSubmatch(body)
	timestamp := timestampPattern.FindSubmatch(body)
	if len(signature) != 2 || len(timestamp) != 2 {
		return "", "", fmt.Errorf("Google News signature and timestamp were not found")
	}
	return string(signature[1]), string(timestamp[1]), nil
}

func valueOrDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func batchDecode(client *http.Client, id, timestamp, signature string) (string, error) {
	var date any = timestamp
	if numeric, err := strconv.ParseInt(timestamp, 10, 64); err == nil {
		date = numeric
	}
	inner, err := json.Marshal([]any{
		"garturlreq",
		[]any{
			[]any{"X", "X", []string{"X", "X"}, nil, nil, 1, 1, "US:en", nil, 1, nil, nil, nil, nil, nil, 0, 1},
			"X", "X", 1, []int{1, 1, 1}, 1, 1, nil, 0, 0, nil, 0,
		},
		id, date, signature,
	})
	if err != nil {
		return "", err
	}
	outer, err := json.Marshal([]any{[]any{[]any{"Fbv4je", string(inner), nil, "0"}}})
	if err != nil {
		return "", err
	}
	form := url.Values{"f.req": {string(outer)}}
	req, err := http.NewRequest(http.MethodPost, "https://news.google.com/_/DotsSplashUi/data/batchexecute", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=UTF-8")
	req.Header.Set("User-Agent", "Mozilla/5.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Google News returned %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}
	start := bytes.Index(body, []byte("[["))
	if start < 0 {
		return "", fmt.Errorf("malformed Google News response")
	}
	var rows [][]any
	if err := json.Unmarshal(body[start:], &rows); err != nil {
		return "", fmt.Errorf("parse Google News response: %w", err)
	}
	for _, row := range rows {
		if len(row) < 3 || row[1] != "Fbv4je" || row[2] == nil {
			continue
		}
		payload, ok := row[2].(string)
		if !ok {
			continue
		}
		var decoded []any
		if json.Unmarshal([]byte(payload), &decoded) != nil || len(decoded) < 2 || decoded[0] != "garturlres" {
			continue
		}
		if publisherURL, ok := decoded[1].(string); ok && (strings.HasPrefix(publisherURL, "https://") || strings.HasPrefix(publisherURL, "http://")) {
			return publisherURL, nil
		}
	}
	return "", fmt.Errorf("publisher URL was not present in Google News response")
}
