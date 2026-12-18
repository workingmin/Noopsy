package aigateway

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// PublicChannel is the masked view exposed on /v1/channels.
type PublicChannel struct {
	Name       string `json:"name"`
	Protocol   string `json:"protocol"`
	BaseHost   string `json:"base_host"`
	Model      string `json:"model"`
	Configured bool   `json:"configured"`
}

// Registry holds the configured channels in priority order.
type Registry struct {
	channels []Channel
}

// ParseChannelsJSON decodes LLM_CHANNELS and validates each entry.
func ParseChannelsJSON(raw string) ([]Channel, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var channels []Channel
	if err := json.Unmarshal([]byte(raw), &channels); err != nil {
		return nil, fmt.Errorf("LLM_CHANNELS must be a JSON array: %w", err)
	}
	return channels, nil
}

// NewRegistry validates channels and returns a registry.
func NewRegistry(channels []Channel) (*Registry, error) {
	seen := make(map[string]struct{}, len(channels))
	out := make([]Channel, 0, len(channels))
	for i, ch := range channels {
		ch.Name = strings.TrimSpace(ch.Name)
		if ch.Name == "" {
			ch.Name = fmt.Sprintf("channel-%d", i+1)
		}
		if _, ok := seen[ch.Name]; ok {
			return nil, fmt.Errorf("duplicate channel name %q", ch.Name)
		}
		seen[ch.Name] = struct{}{}

		ch.Protocol = strings.TrimSpace(ch.Protocol)
		if ch.Protocol == "" {
			ch.Protocol = ProtocolOpenAIChat
		}
		if ch.Protocol != ProtocolOpenAIChat {
			return nil, fmt.Errorf("channel %q uses unsupported protocol %q", ch.Name, ch.Protocol)
		}

		base, err := url.Parse(strings.TrimSpace(ch.BaseURL))
		if err != nil || base.Host == "" || (base.Scheme != "http" && base.Scheme != "https") {
			return nil, fmt.Errorf("channel %q has invalid base_url", ch.Name)
		}
		ch.BaseURL = strings.TrimSuffix(base.String(), "/")
		if ch.TimeoutSeconds <= 0 {
			ch.TimeoutSeconds = 60
		}
		out = append(out, ch)
	}
	return &Registry{channels: out}, nil
}

// Default returns the first configured channel.
func (r *Registry) Default() (Channel, bool) {
	if r == nil || len(r.channels) == 0 {
		return Channel{}, false
	}
	return r.channels[0], true
}

// Len returns the number of channels.
func (r *Registry) Len() int {
	if r == nil {
		return 0
	}
	return len(r.channels)
}

// Public returns masked channel metadata; API keys never leave the process.
func (r *Registry) Public() []PublicChannel {
	if r == nil {
		return []PublicChannel{}
	}
	out := make([]PublicChannel, 0, len(r.channels))
	for _, ch := range r.channels {
		host := ""
		if base, err := url.Parse(ch.BaseURL); err == nil {
			host = base.Host
		}
		out = append(out, PublicChannel{
			Name:       ch.Name,
			Protocol:   ch.Protocol,
			BaseHost:   host,
			Model:      ch.Model,
			Configured: ch.APIKey != "",
		})
	}
	return out
}
