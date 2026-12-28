package domain

import "testing"

func TestEnvironmentLayersReturnWritableMaps(t *testing.T) {
	for _, raw := range []string{"", "null", " \nnull\t", "{}", `{"MODE":"dev"}`} {
		env := &ApplicationEnvironment{EnvVarsJSON: raw}
		target := &ApplicationEnvTarget{EnvOverrideJSON: raw}
		for layer, parse := range map[string]func() (map[string]string, error){"environment": env.ParseEnvVars, "instance": target.ParseEnvOverride} {
			vars, err := parse()
			if err != nil || vars == nil {
				t.Errorf("%s: parse %q = %#v, %v; want writable map", layer, raw, vars, err)
				continue
			}
			vars["EXTRA"] = "1"
			if raw == `{"MODE":"dev"}` && vars["MODE"] != "dev" {
				t.Errorf("%s: lost value after merge", layer)
			}
		}
	}
	if _, err := parseEnvMap("{"); err == nil {
		t.Error("malformed JSON accepted")
	}
}
