package loadconf

import (
	"os"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

type Test struct {
	First  string `yaml:"first" env:"FIRST" env-required:"true"`
	InTest struct {
		Second float64 `yaml:"second" env:"SECOND"`
		Third  uint16  `yaml:"third" env:"THIRD"`
	} `yaml:"in_test"`
}

type TestConfig struct {
	Test Test `yaml:"test"`
}

const sampleYAML = `
test:
  first: first
  in_test:
    second: 2.25
    third: 3
`

const failYAML = `
test:
  in_test:
    second: 2.25
    third: 3
`

// Helpers
func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "cfg.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return path
}

func checkTest(t *testing.T, cfg Test) {
	t.Helper()
	So(cfg.First, ShouldEqual, "first")
	So(cfg.InTest.Second, ShouldEqual, 2.25)
	So(cfg.InTest.Third, ShouldEqual, uint16(3))
}

func expectError(t *testing.T, fn func() (*TestConfig, error)) {
	t.Helper()
	_, err := fn()
	So(err, ShouldNotBeNil)
}

func expectPanic(t *testing.T, fn func()) {
	t.Helper()
	So(fn, ShouldPanic)
}

func expectSuccess(t *testing.T, fn func() (*TestConfig, error), check func(*TestConfig)) {
	t.Helper()
	cfg, err := fn()
	So(err, ShouldBeNil)
	check(cfg)
}

func expectSuccessNoPanic(t *testing.T, fn func() *TestConfig, check func(*TestConfig)) {
	t.Helper()
	var cfg *TestConfig
	So(func() { cfg = fn() }, ShouldNotPanic)
	check(cfg)
}

func TestLoad(t *testing.T) {
	Convey("Given no config path environment variable", t, func() {
		Convey("When calling Load, Then it returns an error", func() {
			expectError(t, Load[TestConfig])
		})
		Convey("When calling MustLoad, Then it panics", func() {
			expectPanic(t, func() { MustLoad[TestConfig]() })
		})
	})

	Convey("Given a valid config file", t, func() {
		path := writeTempConfig(t, sampleYAML)

		Convey("When config path is set in environment", func() {
			os.Setenv(ConfigPath, path)
			defer os.Unsetenv(ConfigPath)

			expectSuccess(t, Load[TestConfig], func(cfg *TestConfig) {
				checkTest(t, cfg.Test)
			})
			expectSuccessNoPanic(t, MustLoad[TestConfig], func(cfg *TestConfig) {
				checkTest(t, cfg.Test)
			})
		})

		Convey("When using default path", func() {
			expectSuccess(t, func() (*TestConfig, error) {
				return LoadWithDefault[TestConfig](path)
			}, func(cfg *TestConfig) {
				checkTest(t, cfg.Test)
			})

			expectSuccessNoPanic(t, func() *TestConfig {
				return MustLoadWithDefault[TestConfig](path)
			}, func(cfg *TestConfig) {
				checkTest(t, cfg.Test)
			})
		})

		Convey("When environment overrides values", func() {
			os.Setenv(ConfigPath, path)
			defer os.Unsetenv(ConfigPath)
			os.Setenv("FIRST", "NotFirst")
			defer os.Unsetenv("FIRST")
			os.Setenv("SECOND", "3.3")
			defer os.Unsetenv("SECOND")

			expectSuccess(t, LoadWithEnv[TestConfig], func(cfg *TestConfig) {
				So(cfg.Test.First, ShouldEqual, "NotFirst")
				So(cfg.Test.InTest.Second, ShouldEqual, 3.3)
				So(cfg.Test.InTest.Third, ShouldEqual, uint16(3))
			})

			expectSuccessNoPanic(t, MustLoadWithEnv[TestConfig], func(cfg *TestConfig) {
				So(cfg.Test.First, ShouldEqual, "NotFirst")
				So(cfg.Test.InTest.Second, ShouldEqual, 3.3)
				So(cfg.Test.InTest.Third, ShouldEqual, uint16(3))
			})
		})
	})

	Convey("Given an invalid config file", t, func() {
		path := writeTempConfig(t, failYAML)

		Convey("When config path is set in environment", func() {
			os.Setenv(ConfigPath, path)
			defer os.Unsetenv(ConfigPath)

			expectError(t, Load[TestConfig])
			expectPanic(t, func() { MustLoad[TestConfig]() })
		})

		Convey("When using default path", func() {
			expectError(t, func() (*TestConfig, error) {
				return LoadWithDefault[TestConfig](path)
			})
			expectPanic(t, func() { MustLoadWithDefault[TestConfig](path) })
		})

		Convey("When environment overrides values", func() {
			os.Setenv(ConfigPath, path)
			defer os.Unsetenv(ConfigPath)
			os.Setenv("SECOND", "3.3")
			defer os.Unsetenv("SECOND")

			expectError(t, LoadWithEnv[TestConfig])
			expectPanic(t, func() { MustLoadWithEnv[TestConfig]() })
		})
	})

	Convey("Given only environment variables", t, func() {
		Convey("When they are valid", func() {
			os.Setenv("FIRST", "first")
			defer os.Unsetenv("FIRST")
			os.Setenv("SECOND", "2.25")
			defer os.Unsetenv("SECOND")
			os.Setenv("THIRD", "3")
			defer os.Unsetenv("THIRD")

			expectSuccess(t, LoadWithOnlyEnv[TestConfig], func(cfg *TestConfig) {
				checkTest(t, cfg.Test)
			})
			expectSuccessNoPanic(t, MustLoadWithOnlyEnv[TestConfig], func(cfg *TestConfig) {
				checkTest(t, cfg.Test)
			})
		})

		Convey("When they are invalid", func() {
			os.Setenv("FIRST", "first")
			defer os.Unsetenv("FIRST")
			os.Setenv("SECOND", "3.3")
			defer os.Unsetenv("SECOND")
			os.Setenv("THIRD", "3.3")
			defer os.Unsetenv("THIRD")

			expectError(t, LoadWithOnlyEnv[TestConfig])
			expectPanic(t, func() { MustLoadWithOnlyEnv[TestConfig]() })
		})
	})

	Convey("Given a non-existent file path", t, func() {
		path := "path/to/file"

		Convey("When config path is set in environment", func() {
			os.Setenv(ConfigPath, path)
			defer os.Unsetenv(ConfigPath)

			expectError(t, Load[TestConfig])
			expectPanic(t, func() { MustLoad[TestConfig]() })
		})

		Convey("When environment overrides values", func() {
			os.Setenv(ConfigPath, path)
			defer os.Unsetenv(ConfigPath)
			os.Setenv("SECOND", "3.3")
			defer os.Unsetenv("SECOND")

			expectError(t, LoadWithEnv[TestConfig])
			expectPanic(t, func() { MustLoadWithEnv[TestConfig]() })
		})

		Convey("When using default path", func() {
			expectError(t, func() (*TestConfig, error) {
				return LoadWithDefault[TestConfig](path)
			})
			expectPanic(t, func() { MustLoadWithDefault[TestConfig](path) })
		})
	})
}
