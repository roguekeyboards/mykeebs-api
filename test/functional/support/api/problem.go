package api

import (
	"encoding/json"
	"net/http"

	. "github.com/onsi/ginkgo/v2" //nolint:staticcheck,revive // Ginkgo's dot-import convention, matching every spec file
	. "github.com/onsi/gomega"    //nolint:staticcheck,revive // ditto
)

// InvalidParamNames decodes resp's problem+json body and returns the name of
// each of its invalid_params.
func InvalidParamNames(resp *http.Response) []string {
	GinkgoHelper()

	var problem struct {
		InvalidParams []struct {
			Name string `json:"name"`
		} `json:"invalid_params"`
	}
	Expect(json.NewDecoder(resp.Body).Decode(&problem)).To(Succeed())

	names := make([]string, len(problem.InvalidParams))
	for i, p := range problem.InvalidParams {
		names[i] = p.Name
	}

	return names
}
