package cfapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/cloudflare/cloudflare-go/v7/option"
	"github.com/cloudflare/cloudflare-go/v7/origin_ca_certificates"
	"github.com/cloudflare/cloudflare-go/v7/ssl"
	"github.com/cloudflare/origin-ca-issuer/internal/version"
)

type Interface interface {
	Sign(context.Context, *SignRequest) (*SignResponse, error)
}

type Client struct {
	service *origin_ca_certificates.OriginCACertificateService
	options []option.RequestOption
}

func New(options ...Options) *Client {
	c := &Client{
		options: []option.RequestOption{
			option.WithHeader("user-agent", "origin-ca-issuer/"+version.Version()),
			option.WithEnvironmentProduction(),
		},
	}

	for _, opt := range options {
		opt(c)
	}

	c.service = origin_ca_certificates.NewOriginCACertificateService(c.options...)

	return c
}

type CertificateRequestType = origin_ca_certificates.CertificateRequestType

const (
	CertificateRequestTypeOriginRSA = origin_ca_certificates.CertificateRequestTypeOriginRSA
	CertificateRequestTypeOriginECC = origin_ca_certificates.CertificateRequestTypeOriginECC
)

type RequestValidity = ssl.RequestValidity

const (
	RequestValidity7    = ssl.RequestValidity7
	RequestValidity30   = ssl.RequestValidity30
	RequestValidity90   = ssl.RequestValidity90
	RequestValidity365  = ssl.RequestValidity365
	RequestValidity730  = ssl.RequestValidity730
	RequestValidity1095 = ssl.RequestValidity1095
	RequestValidity5475 = ssl.RequestValidity5475
)

type Options func(c *Client)

func WithToken(token []byte) Options {
	return func(c *Client) {
		c.options = append(c.options, option.WithAPIToken(string(token)))
	}
}

func WithClient(client *http.Client) Options {
	return func(c *Client) {
		c.options = append(c.options, option.WithHTTPClient(client))
	}
}

type SignRequest struct {
	Hostnames []string
	Validity  RequestValidity
	Type      CertificateRequestType
	CSR       string
}

type SignResponse struct {
	Certificate string
}

type APIError struct {
	Err   error
	RayID string
}

func (a *APIError) Error() string {
	return fmt.Sprintf("Cloudflare API Error ray_id=%s: %v", a.RayID, a.Err)
}

func (a *APIError) Unwrap() error {
	return a.Err
}

func (c *Client) Sign(ctx context.Context, req *SignRequest) (*SignResponse, error) {
	body := origin_ca_certificates.OriginCACertificateNewParams{}
	body.Csr.Value, body.Csr.Present = req.CSR, true
	body.Hostnames.Value, body.Hostnames.Present = req.Hostnames, true
	body.RequestType.Value, body.RequestType.Present = req.Type, true
	body.RequestedValidity.Value, body.RequestedValidity.Present = req.Validity, true

	res, err := c.service.New(ctx, body)
	apierror, ok := errors.AsType[*origin_ca_certificates.Error](err)
	if err != nil {
		if ok {
			return nil, &APIError{
				Err:   err,
				RayID: apierror.Response.Header.Get("cf-ray"),
			}
		}
		return nil, err
	}

	sr := &SignResponse{
		Certificate: res.Certificate,
	}

	return sr, nil
}
