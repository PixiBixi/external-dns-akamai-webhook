/*
Copyright 2026 Jeremy Delgado.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package akamai

import (
	"os"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// unsetenv clears a variable for the test and restores it afterwards.
func unsetenv(t *testing.T, name string) {
	t.Helper()
	t.Setenv(name, "")
	require.NoError(t, os.Unsetenv(name))
}

// edgegrid returns an empty config, without error, when the environment is
// incomplete and no file is given. That must fail at startup, not on every call.
func TestBuildConfigRejectsIncompleteCredentials(t *testing.T) {
	t.Setenv("AKAMAI_HOST", "host.luna.akamaiapis.net")
	t.Setenv("AKAMAI_CLIENT_TOKEN", "token")
	t.Setenv("AKAMAI_ACCESS_TOKEN", "access")
	unsetenv(t, "AKAMAI_CLIENT_SECRET")

	_, err := buildConfig(Credentials{EdgercSection: "default"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "incomplete")
}

func TestBuildConfigReadsTheSDKEnvironment(t *testing.T) {
	t.Setenv("AKAMAI_HOST", "host.luna.akamaiapis.net")
	t.Setenv("AKAMAI_CLIENT_TOKEN", "token")
	t.Setenv("AKAMAI_CLIENT_SECRET", "secret")
	t.Setenv("AKAMAI_ACCESS_TOKEN", "access")

	cfg, err := buildConfig(Credentials{EdgercSection: "default"})
	require.NoError(t, err)
	assert.Equal(t, "host.luna.akamaiapis.net", cfg.Host)
}

// The SDK creates its rate limiter lazily in a package global, without a lock.
// NewClient creates it first, so concurrent requests only ever read it. Run with
// -race: it only catches a regression when no earlier test primed the limiter.
func TestNewClientPrimesTheRequestLimiter(t *testing.T) {
	creds := Credentials{
		ServiceConsumerDomain: "host.luna.akamaiapis.net",
		ClientToken:           "token",
		ClientSecret:          "secret",
		AccessToken:           "access",
		RequestLimit:          1000,
	}
	_, err := NewClient(creds, "test")
	require.NoError(t, err)

	cfg, err := buildConfig(creds)
	require.NoError(t, err)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() { cfg.CheckRequestLimit(creds.RequestLimit) })
	}
	wg.Wait()
}
