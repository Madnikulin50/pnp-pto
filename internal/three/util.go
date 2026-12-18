package three

import (
	"github.com/madnikulin50/pnp-pto/assets"
	"github.com/madnikulin50/pnp-pto/internal/canonjson"
	"github.com/madnikulin50/pnp-pto/internal/pyx"
)

func assetsRead(name string) ([]byte, error) {
	return assets.FS.ReadFile(name)
}

func parseJSONPreservingNumbers(text string) (any, error) {
	return canonjson.ParseCanonical([]byte(text))
}

var _ = pyx.M{}
