package httpmiddleware

import "net/http"

type responseWriterDelegator struct {
	http.ResponseWriter
	statusCode    int
	written       int64
	headerWritten bool
}

func newResponseWriterDelegator(w http.ResponseWriter) *responseWriterDelegator {
	return &responseWriterDelegator{ResponseWriter: w, statusCode: http.StatusOK}
}

func (r *responseWriterDelegator) WriteHeader(statusCode int) {
	if r.headerWritten {
		return
	}

	r.statusCode = statusCode
	r.headerWritten = true
	r.ResponseWriter.WriteHeader(statusCode)
}

func (r *responseWriterDelegator) Write(buff []byte) (int, error) {
	if !r.headerWritten {
		r.headerWritten = true
	}

	n, err := r.ResponseWriter.Write(buff)
	r.written += int64(n)

	return n, err
}

func (r *responseWriterDelegator) HeaderWritten() bool {
	return r.headerWritten
}

func (r *responseWriterDelegator) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}
