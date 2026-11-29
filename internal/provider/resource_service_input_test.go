package provider

import (
	"encoding/json"
	"reflect"
	"sort"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Settings the configuration does not manage must not be sent: Railway rejects
// serviceInstanceUpdate with "Problem processing request" when the unmanaged
// fields are sent with zero values (cronSchedule: null, dockerfilePath: "",
// drainingSeconds: 0, ipv6EgressEnabled: false, overlapSeconds: 0).
func TestBuildServiceInstanceInputOmitsUnmanagedSettings(t *testing.T) {
	data := &ServiceResourceModel{
		CronSchedule:                       types.StringNull(),
		RootDirectory:                      types.StringNull(),
		ConfigPath:                         types.StringNull(),
		SourceImage:                        types.StringValue("ghcr.io/example/app@sha256:0000"),
		SourceImagePrivateRegistryUsername: types.StringValue("user"),
		SourceImagePrivateRegistryPassword: types.StringValue("secret"),
	}

	payload, err := json.Marshal(buildServiceInstanceInput(data, nil))
	if err != nil {
		t.Fatal(err)
	}

	var fields map[string]interface{}
	if err := json.Unmarshal(payload, &fields); err != nil {
		t.Fatal(err)
	}

	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	if want := []string{"registryCredentials"}; !reflect.DeepEqual(keys, want) {
		t.Fatalf("sent fields = %v, want %v", keys, want)
	}
}

func TestBuildServiceInstanceInputSendsConfiguredCronSchedule(t *testing.T) {
	data := &ServiceResourceModel{
		CronSchedule:  types.StringValue("0 * * * *"),
		RootDirectory: types.StringNull(),
		ConfigPath:    types.StringNull(),
	}

	input := buildServiceInstanceInput(data, nil)
	if input.CronSchedule == nil || *input.CronSchedule != "0 * * * *" {
		t.Fatalf("cronSchedule = %v, want the configured schedule", input.CronSchedule)
	}
}
