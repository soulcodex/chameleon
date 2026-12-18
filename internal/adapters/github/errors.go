package github

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	gogithub "github.com/google/go-github/v93/github"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

var (
	errBlobSize  = errors.New("blob size exceeded")
	errBlobWrite = errors.New("blob write failed")
)

func (o *operation) call(ctx context.Context, fn func(context.Context) error) error {
	requestCtx, cancel, err := o.requestContext(ctx)
	if err != nil {
		return err
	}
	defer cancel()
	callErr := fn(requestCtx)
	if callErr != nil {
		return o.mapError(ctx, requestCtx, callErr)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if requestCtx.Err() != nil {
		return skillapp.ErrAcquisitionLimits
	}
	return nil
}

func (o *operation) requestContext(ctx context.Context) (context.Context, context.CancelFunc, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	remaining := operationTimeout - time.Since(o.start)
	if remaining <= 0 {
		return nil, nil, skillapp.ErrAcquisitionLimits
	}
	timeout := requestTimeout
	if remaining < timeout {
		timeout = remaining
	}
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	return requestCtx, cancel, nil
}

func (o *operation) mapError(parent context.Context, requestCtx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if parent.Err() != nil {
		return parent.Err()
	}
	if requestCtx.Err() != nil {
		return skillapp.ErrAcquisitionLimits
	}
	if errors.Is(err, skillapp.ErrAcquisitionScratch) {
		return skillapp.ErrAcquisitionScratch
	}
	if errors.Is(err, errBlobSize) {
		return skillapp.ErrAcquisitionBlobMismatch
	}
	if errors.Is(err, errBlobWrite) {
		return skillapp.ErrAcquisitionScratch
	}
	if errors.Is(err, errRedirectRefused) {
		return skillapp.ErrAcquisitionRedirect
	}
	if errors.Is(err, errRequestLimit) || errors.Is(err, errResponseLimit) || errors.Is(err, errTotalLimit) {
		return skillapp.ErrAcquisitionLimits
	}
	if errors.Is(err, context.Canceled) {
		return context.Canceled
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return skillapp.ErrAcquisitionLimits
	}
	if isHeaderLimitError(err) {
		return skillapp.ErrAcquisitionLimits
	}
	var rateLimit *gogithub.RateLimitError
	if errors.As(err, &rateLimit) {
		return skillapp.ErrAcquisitionRateLimited
	}
	var abuseLimit *gogithub.AbuseRateLimitError
	if errors.As(err, &abuseLimit) {
		return skillapp.ErrAcquisitionRateLimited
	}
	var redirection *gogithub.RedirectionError
	if errors.As(err, &redirection) {
		return skillapp.ErrAcquisitionRedirect
	}
	var errorResponse *gogithub.ErrorResponse
	if errors.As(err, &errorResponse) {
		return mapHTTPStatus(errorResponse.Response)
	}
	var accepted *gogithub.AcceptedError
	if errors.As(err, &accepted) {
		return skillapp.ErrAcquisitionTransport
	}
	if errors.Is(err, gogithub.ErrPathForbidden) {
		return skillapp.ErrAcquisitionMalformed
	}
	return skillapp.ErrAcquisitionTransport
}

func mapHTTPStatus(response *http.Response) error {
	if response == nil {
		return skillapp.ErrAcquisitionTransport
	}
	switch response.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return skillapp.ErrAcquisitionUnauthorized
	case http.StatusNotFound, http.StatusGone:
		return skillapp.ErrAcquisitionNotFound
	case http.StatusTooManyRequests:
		return skillapp.ErrAcquisitionRateLimited
	}
	if response.StatusCode >= http.StatusMultipleChoices && response.StatusCode < http.StatusBadRequest {
		return skillapp.ErrAcquisitionRedirect
	}
	if response.StatusCode >= http.StatusInternalServerError {
		return skillapp.ErrAcquisitionTransport
	}
	return skillapp.ErrAcquisitionMalformed
}

func isHeaderLimitError(err error) bool {
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "response headers exceeded") ||
		strings.Contains(text, "header list") && strings.Contains(text, "exceed")
}
