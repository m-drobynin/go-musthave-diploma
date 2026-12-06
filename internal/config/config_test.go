package config

import (
	"flag"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetAppConfig(t *testing.T) {
	expectedConfig := AppConfig{
		AccuralSystemAddress: "http://accural.com:54321",
		RunAddress:           "http://localhost:1234",
		DatabaseURI:          "database_connection_string",
		JWTSecret:            "jwt_secret_token",
	}

	cases := []struct {
		name    string
		envArgs map[string]string
		cmdArgs map[string]string
	}{
		{
			name: "with env only",
			envArgs: map[string]string{
				"RUN_ADDRESS":            "http://localhost:1234",
				"DATABASE_URI":           "database_connection_string",
				"ACCRUAL_SYSTEM_ADDRESS": "http://accural.com:54321",
				"JWT_SECRET":             "jwt_secret_token",
			},
			cmdArgs: map[string]string{},
		},
		{
			name:    "with cmd only",
			envArgs: map[string]string{},
			cmdArgs: map[string]string{
				"-a":     "http://localhost:1234",
				"-d":     "database_connection_string",
				"-r":     "http://accural.com:54321",
				"-token": "jwt_secret_token",
			},
		},
		{
			name: "with env and cmd",
			envArgs: map[string]string{
				"RUN_ADDRESS":            "http://localhost:1234",
				"DATABASE_URI":           "database_connection_string",
				"ACCRUAL_SYSTEM_ADDRESS": "http://accural.com:54321",
				"JWT_SECRET":             "jwt_secret_token",
			},
			cmdArgs: map[string]string{
				"-a":     "http://localhost:4321",
				"-d":     "cmd_database_connection_string",
				"-r":     "http://accural.com:1234",
				"-token": "cmd_jwt_secret_token",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			oldArgs := os.Args
			oldFlags := flag.CommandLine

			t.Cleanup(func() {
				os.Args = oldArgs
				flag.CommandLine = oldFlags
			})

			flag.CommandLine = flag.NewFlagSet("test", flag.ContinueOnError)

			os.Args = []string{"test"}

			for k, v := range tc.cmdArgs {
				os.Args = append(os.Args, k, v)
			}

			for _, key := range []string{
				"RUN_ADDRESS",
				"DATABASE_URI",
				"ACCRUAL_SYSTEM_ADDRESS",
				"JWT_SECRET",
			} {
				t.Setenv(key, tc.envArgs[key])
			}

			res, err := GetAppConfig()

			require.NoError(t, err)

			assert.Equal(t, expectedConfig.RunAddress, res.RunAddress)
			assert.Equal(t, expectedConfig.DatabaseURI, res.DatabaseURI)
			assert.Equal(t, expectedConfig.AccuralSystemAddress, res.AccuralSystemAddress)
			assert.Equal(t, expectedConfig.JWTSecret, res.JWTSecret)
		})
	}
}
