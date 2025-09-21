package handler

import (
	"net/http"
)

type ComplexHandler struct{}

func New() *ComplexHandler { return &ComplexHandler{} }

func (h *ComplexHandler) Do(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("complex ok"))
}
