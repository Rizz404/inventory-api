package gtranslate

import (
	"context"
	"fmt"

	"github.com/bregydoc/gtranslate"
	"golang.org/x/text/language"
)

// * maxInFlight bounds library calls that may never return (it retries forever on 429/5xx without a timeout)
const maxInFlight = 8

// * translateFunc is swappable in tests
var translateFunc = gtranslate.Translate

// Client wraps the gtranslate functionality
type Client struct {
	sem chan struct{}
}

// NewClient creates a new gtranslate client
func NewClient() *Client {
	return &Client{sem: make(chan struct{}, maxInFlight)}
}

// langCodeToTag converts language code string to language.Tag
func langCodeToTag(code string) language.Tag {
	switch code {
	case "en":
		return language.English
	case "id":
		return language.Indonesian
	case "ja":
		return language.Japanese
	case "zh":
		return language.Chinese
	case "es":
		return language.Spanish
	case "fr":
		return language.French
	case "de":
		return language.German
	default:
		tag, err := language.Parse(code)
		if err != nil {
			return language.English // default fallback
		}
		return tag
	}
}

// * call runs the library in a goroutine so ctx is honored and a library panic cannot crash the process.
// * shortcut: a hung library call leaks its goroutine until the HTTP request ends; bounded by maxInFlight, replace the library to fix fully.
func (c *Client) call(ctx context.Context, text string, from, to language.Tag) (string, error) {
	// * Seeder and tests pass a nil translator; NewClient always initializes sem
	if c == nil || c.sem == nil {
		return "", fmt.Errorf("gtranslate: client not initialized")
	}
	select {
	case c.sem <- struct{}{}:
	case <-ctx.Done():
		return "", ctx.Err()
	}

	type result struct {
		text string
		err  error
	}
	done := make(chan result, 1)
	translate := translateFunc
	go func() {
		defer func() { <-c.sem }()
		defer func() {
			if r := recover(); r != nil {
				done <- result{err: fmt.Errorf("gtranslate: panic: %v", r)}
			}
		}()
		translated, err := translate(text, from, to)
		done <- result{text: translated, err: err}
	}()

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case r := <-done:
		return r.text, r.err
	}
}

// Translate translates text from source language to target language
// sourceLang: language code (e.g., "en", "id", "ja")
// targetLang: language code (e.g., "en", "id", "ja")
func (c *Client) Translate(ctx context.Context, text, sourceLang, targetLang string) (string, error) {
	return c.call(ctx, text, langCodeToTag(sourceLang), langCodeToTag(targetLang))
}

// TranslateAuto translates text with auto-detection of source language
func (c *Client) TranslateAuto(ctx context.Context, text, targetLang string) (string, error) {
	return c.call(ctx, text, language.Und, langCodeToTag(targetLang))
}
