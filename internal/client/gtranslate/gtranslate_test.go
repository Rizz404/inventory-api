package gtranslate

import (
	"context"
	"errors"
	"testing"
	"time"

	"golang.org/x/text/language"
)

func TestTranslateHonorsCtxAndRecoversPanic(t *testing.T) {
	orig := translateFunc
	defer func() { translateFunc = orig }()

	block := make(chan struct{})
	defer close(block)
	translateFunc = func(string, language.Tag, language.Tag, ...string) (string, error) {
		<-block
		return "", nil
	}
	c := NewClient()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := c.Translate(ctx, "hi", "en", "id"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("want deadline exceeded, got %v", err)
	}

	translateFunc = func(string, language.Tag, language.Tag, ...string) (string, error) {
		var s []interface{}
		_ = s[0].(string) // * simulate library panic on unexpected JSON
		return "", nil
	}
	if _, err := c.TranslateAuto(context.Background(), "hi", "id"); err == nil {
		t.Fatal("want error from recovered panic")
	}

	translateFunc = func(string, language.Tag, language.Tag, ...string) (string, error) { return "halo", nil }
	if got, err := c.Translate(context.Background(), "hi", "en", "id"); err != nil || got != "halo" {
		t.Fatalf("got %q, %v", got, err)
	}
}
