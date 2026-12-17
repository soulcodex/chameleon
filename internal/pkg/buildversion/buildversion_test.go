package buildversion

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	testDevVersion     = "0.1.0"
	testFullCommit     = "0123456789abcdef0123456789abcdef01234567"
	testReleaseTag     = "v0.1.0"
	testAbbreviatedRef = "0123456"
)

func TestResolveSchemaSourceChannels(t *testing.T) {
	testCases := []struct {
		name     string
		version  string
		channel  string
		explicit string
		want     string
	}{
		{name: "dev unconfigured", version: testDevVersion, channel: ChannelDev, want: ""},
		{name: "dev full commit", version: testDevVersion, channel: ChannelDev, explicit: testFullCommit, want: testFullCommit},
		{name: "dev abbreviated rejected", version: testDevVersion, channel: ChannelDev, explicit: testAbbreviatedRef, want: ""},
		{name: "dev branch rejected", version: testDevVersion, channel: ChannelDev, explicit: "main", want: ""},
		{name: "dev uppercase rejected", version: testDevVersion, channel: ChannelDev, explicit: strings.ToUpper(testFullCommit), want: ""},
		{name: "release derives tag", version: testDevVersion, channel: ChannelRelease, want: testReleaseTag},
		{name: "release ignores dev ref", version: testDevVersion, channel: ChannelRelease, explicit: testFullCommit, want: testReleaseTag},
		{name: "release rejects malformed version", version: "1.0", channel: ChannelRelease, want: ""},
		{name: "release rejects leading zero", version: "01.0.0", channel: ChannelRelease, want: ""},
		{name: "unknown channel", version: testDevVersion, channel: "candidate", want: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, ResolveSchemaSource(testCase.version, testCase.channel, testCase.explicit))
		})
	}
}

func TestValidSchemaSource(t *testing.T) {
	valid := []string{testFullCommit, testReleaseTag, strings.Repeat("a", 64)}
	for _, ref := range valid {
		assert.True(t, ValidSchemaSource(ref), "ValidSchemaSource(%q) = false, want true", ref)
	}
	invalid := []string{"", "main", "latest", testAbbreviatedRef, "v0.1", "v1.2.3.4", "v1.2.3-beta", "v01.2.3", "https://example.invalid/schema.json"}
	for _, ref := range invalid {
		assert.False(t, ValidSchemaSource(ref), "ValidSchemaSource(%q) = true, want false", ref)
	}
}
