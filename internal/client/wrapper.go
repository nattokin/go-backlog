package client

import (
	"io"
	"mime/multipart"
)

// Wrapper abstracts I/O operations used in multipart uploads to allow test injection.
type Wrapper interface {
	Copy(dst io.Writer, src io.Reader) error
	NewMultipartWriter(w io.Writer) MultipartWriter
}

// MultipartWriter is the subset of *multipart.Writer used to build an
// upload body.
type MultipartWriter interface {
	WriteField(fieldname, value string) error
	CreateFormFile(fieldname, filename string) (io.Writer, error)
	FormDataContentType() string
	Close() error
}

// DefaultWrapper is the Wrapper used outside tests. It delegates to io.Copy
// and mime/multipart.
type DefaultWrapper struct{}

// Copy copies src to dst with io.Copy.
func (*DefaultWrapper) Copy(dst io.Writer, src io.Reader) error {
	_, err := io.Copy(dst, src)
	return err
}

// NewMultipartWriter returns a MultipartWriter backed by multipart.NewWriter(w).
func (*DefaultWrapper) NewMultipartWriter(w io.Writer) MultipartWriter {
	return &defaultMultipartWriter{multipart.NewWriter(w)}
}

type defaultMultipartWriter struct {
	*multipart.Writer
}

func (mw *defaultMultipartWriter) WriteField(fieldname, value string) error {
	return mw.Writer.WriteField(fieldname, value)
}

func (mw *defaultMultipartWriter) CreateFormFile(fieldname, filename string) (io.Writer, error) {
	return mw.Writer.CreateFormFile(fieldname, filename)
}

func (mw *defaultMultipartWriter) FormDataContentType() string {
	return mw.Writer.FormDataContentType()
}

func (mw *defaultMultipartWriter) Close() error {
	return mw.Writer.Close()
}
