package humane_test

import (
	"errors"
	"fmt"
	"github.com/sierrasoftworks/humane-errors-go"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestNilError(t *testing.T) {
	err := humane.Wrap(nil, "No error occurred here")
	assert.Nil(t, err, "the nil error should be curried")
}

func TestSimpleError(t *testing.T) {
	err := humane.New("Something exploded unexpectedly", "Avoid exploding things...")
	assert.Equal(t, "Something exploded unexpectedly", err.Error())
	assert.Contains(t, err.Advice(), "Avoid exploding things...")
	assert.Nil(t, err.Cause())

	assert.Equal(t, `Something exploded unexpectedly

To fix this, you can try:
 - Avoid exploding things...`, err.Display())
}

func TestErrorNoAdvice(t *testing.T) {
	err := humane.New("Something went wrong")
	assert.Equal(t, "Something went wrong", err.Display())
}

func TestErrorWithCause(t *testing.T) {
	err := humane.Wrap(
		humane.New("This code is broken", "Ask us to not write broken code"),
		"Something broke",
		"Go yell at us on Twitter",
	)

	assert.Equal(t, `Something broke

To fix this, you can try:
 - Ask us to not write broken code
 - Go yell at us on Twitter

This was caused by:
 - This code is broken`, err.Display())
}

func TestErrorWithDeepCauseAdviceRendersOnce(t *testing.T) {
	err := humane.Wrap(
		humane.Wrap(
			errors.New("disk full"),
			"failed to write file",
			"free up some disk space",
		),
		"failed to save settings",
		"try saving again",
	)

	assert.Equal(t, `failed to save settings

To fix this, you can try:
 - free up some disk space
 - try saving again

This was caused by:
 - failed to write file
 - disk full`, err.Display())
}

func TestErrorWithAdviceAtMultipleDepths(t *testing.T) {
	err := humane.Wrap(
		humane.Wrap(
			humane.New("token expired", "log in again"),
			"failed to authenticate",
			"check your credentials",
		),
		"failed to sync",
		"retry the sync",
	)

	assert.Equal(t, `failed to sync

To fix this, you can try:
 - log in again
 - check your credentials
 - retry the sync

This was caused by:
 - failed to authenticate
 - token expired`, err.Display())
}

func TestErrorDeduplicatesAdvice(t *testing.T) {
	errConfigMissing := humane.New("config file not found", "Run `myapp init` to create a default config.")
	err := humane.Wrapf(
		humane.Wrap(errConfigMissing, "failed to load settings", "Run `myapp init` to create a default config.", "check the --config flag"),
		"Could not start %s.", "myapp",
		humane.WithAdvice("Run `myapp init` to create a default config."),
		humane.WithAdvice("check the --config flag", "see the docs for config locations"),
	)

	assert.Equal(t, `Could not start myapp.

To fix this, you can try:
 - Run `+"`myapp init`"+` to create a default config.
 - check the --config flag
 - see the docs for config locations

This was caused by:
 - failed to load settings
 - config file not found`, err.Display())

	assert.Equal(t, []string{"Run `myapp init` to create a default config.", "check the --config flag", "see the docs for config locations"}, err.Advice(),
		"Advice() should still return this error's own advice unchanged")
}

func TestErrorDisplayDoesNotMutateCauseAdvice(t *testing.T) {
	advice := make([]string, 1, 4)
	advice[0] = "inner advice"
	inner := humane.New("inner", advice...)
	outer := humane.Wrap(inner, "outer", "outer advice")

	_ = outer.Display()
	_ = outer.Display()

	assert.Equal(t, []string{"inner advice"}, inner.Advice())
	assert.Equal(t, "inner advice", advice[:cap(advice)][0])
	assert.Empty(t, advice[:cap(advice)][1], "Display must not write into the cause's advice backing array")
}

func TestNewf(t *testing.T) {
	err := humane.Newf("failed to resolve user %s", "alice@example.com",
		humane.WithAdvice("ensure the user exists"),
	)

	assert.Equal(t, "failed to resolve user alice@example.com", err.Error())
	assert.Equal(t, []string{"ensure the user exists"}, err.Advice())
	assert.Nil(t, err.Cause())
}

func TestNewfNoFormatArgs(t *testing.T) {
	err := humane.Newf("static message",
		humane.WithAdvice("some advice"),
	)

	assert.Equal(t, "static message", err.Error())
	assert.Equal(t, []string{"some advice"}, err.Advice())
}

func TestNewfMultipleFormatArgs(t *testing.T) {
	err := humane.Newf("user %s has %d items", "alice", 42,
		humane.WithAdvice("check inventory"),
	)

	assert.Equal(t, "user alice has 42 items", err.Error())
}

func TestNewfNoOptions(t *testing.T) {
	err := humane.Newf("failed to resolve user %s", "alice@example.com")

	assert.Equal(t, "failed to resolve user alice@example.com", err.Error())
	assert.Empty(t, err.Advice())
	assert.Nil(t, err.Cause())
}

func TestNewfMultipleWithAdvice(t *testing.T) {
	err := humane.Newf("something failed",
		humane.WithAdvice("first advice"),
		humane.WithAdvice("second advice"),
	)

	assert.Equal(t, []string{"first advice", "second advice"}, err.Advice())
}

func TestNewfVariadicWithAdvice(t *testing.T) {
	err := humane.Newf("something failed",
		humane.WithAdvice("advice 1", "advice 2"),
	)

	assert.Equal(t, []string{"advice 1", "advice 2"}, err.Advice())
}

func TestNewfMixedWithAdvice(t *testing.T) {
	err := humane.Newf("something failed",
		humane.WithAdvice("advice 1", "advice 2"),
		humane.WithAdvice("advice 3"),
	)

	assert.Equal(t, []string{"advice 1", "advice 2", "advice 3"}, err.Advice())
}

func TestWrapfNilCause(t *testing.T) {
	err := humane.Wrapf(nil, "failed to resolve %s", "alice")
	assert.Nil(t, err, "wrapf with nil cause should return nil")
}

func TestWrapf(t *testing.T) {
	cause := fmt.Errorf("connection refused")
	err := humane.Wrapf(cause, "failed to connect to %s:%d", "localhost", 5432,
		humane.WithAdvice("check that the database is running"),
	)

	assert.Equal(t, "failed to connect to localhost:5432", err.Error())
	assert.Equal(t, []string{"check that the database is running"}, err.Advice())
	assert.Equal(t, cause, err.Cause())
}

func TestWrapfDisplay(t *testing.T) {
	cause := fmt.Errorf("connection refused")
	err := humane.Wrapf(cause, "failed to connect to %s", "database",
		humane.WithAdvice("check that the database is running"),
		humane.WithAdvice("verify your connection string"),
	)

	assert.Equal(t, `failed to connect to database

To fix this, you can try:
 - check that the database is running
 - verify your connection string

This was caused by:
 - connection refused`, err.Display())
}

func TestWrapfErrorIs(t *testing.T) {
	base := fmt.Errorf("base error")
	err := humane.Wrapf(base, "wrapped %s", "error",
		humane.WithAdvice("some advice"),
	)

	assert.True(t, errors.Is(err, base), "wrapf error should be equivalent to the base error")
	assert.True(t, errors.Is(err, fmt.Errorf("wrapped error")), "wrapf error should be equivalent to an error with the same message")
}

func TestErrorIs(t *testing.T) {
	base := fmt.Errorf("base error")

	err := humane.Wrap(base, "this is a wrapping error")
	assert.True(t, errors.Is(err, base), "the humane error should be equivalent to the base error")
	assert.True(t, errors.Is(err, fmt.Errorf("this is a wrapping error")), "the humane error should be equivalent to an error with the same message")
}
