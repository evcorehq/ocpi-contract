package conformance

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// The headers of OCPI 2.3.0, "Unique message IDs".
const (
	headerRequestID     = "X-Request-ID"
	headerCorrelationID = "X-Correlation-ID"
)

// maxBody is the largest answer that the kit reads, in bytes.
const maxBody = 10 << 20

// errRequest does not repeat the URL, because a URL can hold a password.
var errRequest = errors.New("the base URL cannot be requested")

// answer is what the module sent back.
type answer struct {
	sent   http.Header // The headers of the request.
	status int
	header http.Header
	body   []byte
}

// get sends a GET to the base URL, with every party header but without.
func get(
	ctx context.Context, client *http.Client, target Target, without string,
) (*answer, error) {
	request, err := http.NewRequestWithContext(
		ctx, http.MethodGet, target.Module.URL, http.NoBody,
	)
	if err != nil {
		return nil, errRequest
	}

	target.Party.Write(request.Header)
	request.Header.Del(without)
	request.Header.Set(headerRequestID, rand.Text())
	request.Header.Set(headerCorrelationID, rand.Text())

	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("no answer: %w", err)
	}

	body, err := io.ReadAll(http.MaxBytesReader(nil, response.Body, maxBody))

	err = errors.Join(err, response.Body.Close())
	if err != nil {
		return nil, fmt.Errorf("the answer is cut off: %w", err)
	}

	return &answer{
		sent:   request.Header,
		status: response.StatusCode,
		header: response.Header,
		body:   body,
	}, nil
}
