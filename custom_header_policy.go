package customheaderpolicy

import (
	"context"

	policy "github.com/wso2/api-platform/sdk/core/policy/v1alpha2"
)

type CustomHeaderPolicy struct{}

// Mode opts into the response headers phase only.
func (p *CustomHeaderPolicy) Mode() policy.ProcessingMode {
	return policy.ProcessingMode{
		RequestHeaderMode:  policy.HeaderModeSkip,
		RequestBodyMode:    policy.BodyModeSkip,
		ResponseHeaderMode: policy.HeaderModeProcess,
		ResponseBodyMode:   policy.BodyModeSkip,
	}
}

func (p *CustomHeaderPolicy) OnResponseHeaders(
	ctx context.Context,
	respCtx *policy.ResponseHeaderContext,
	params map[string]interface{},
) policy.ResponseHeaderAction {
	return &policy.DownstreamResponseHeaderModifications{
		HeadersToSet: map[string]string{
			"CustomHeader": "Making",
		},
	}
}

// GetPolicy is the factory function called by the gateway at startup.
func GetPolicy(
	metadata policy.PolicyMetadata,
	params map[string]interface{},
) (policy.Policy, error) {
	return &CustomHeaderPolicy{}, nil
}
