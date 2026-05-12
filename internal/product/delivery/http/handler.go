package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/go-chi/chi/v5"

	"github.com/thekithz/golang-api-pre-test/internal/domain"
)

type Handler struct {
	uc domain.ProductUseCase
}

func New(uc domain.ProductUseCase) *Handler {
	return &Handler{uc: uc}
}

type envelope[T any] struct {
	Successful bool   `json:"successful"`
	ErrorCode  string `json:"error_code"`
	Data       *T     `json:"data"`
}

type createProductReq struct {
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	SalePrice   *float64 `json:"sale_price"`
	Price       float64  `json:"price"`
}

type patchProductReq struct {
	Name        OptionalString  `json:"name"`
	Description OptionalString  `json:"description"`
	SalePrice   OptionalFloat64 `json:"sale_price"`
	Price       OptionalFloat64 `json:"price"`
}

type productDTO struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	Price       float64  `json:"price"`
	SalePrice   *float64 `json:"sale_price"`
}

// CreateProduct godoc
//
//	@Summary		Create product
//	@Description	Create a product
//	@Tags			product
//	@Accept			json
//	@Produce		json
//	@Param			request	body		createProductReq	true	"Create Product"
//	@Success		200		{object}	envelope[domain.CreateProductResult]
//	@Router			/product [post]
func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req createProductReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope[domain.CreateProductResult]{Successful: false, ErrorCode: "VALIDATION_ERROR", Data: nil})
		return
	}

	res, err := h.uc.Create(r.Context(), domain.CreateProductInput{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		SalePrice:   req.SalePrice,
	})
	if err != nil {
		writeJSON(w, httpStatusFromError(err), envelope[domain.CreateProductResult]{Successful: false, ErrorCode: errorCodeFromError(err), Data: nil})
		return
	}

	writeJSON(w, http.StatusOK, envelope[domain.CreateProductResult]{Successful: true, ErrorCode: "", Data: &res})
}

// PatchProduct godoc
//
//	@Summary		Patch product
//	@Description	Patch product fields (supports undefined vs null)
//	@Tags			product
//	@Accept			json
//	@Produce		json
//	@Param			id		path		string			true	"Product ID (uuid)"
//	@Param			request	body		patchProductReq	true	"Patch Product"
//	@Success		200		{object}	envelope[any]
//	@Router			/product/{id} [patch]
func (h *Handler) PatchProduct(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, envelope[any]{Successful: false, ErrorCode: "VALIDATION_ERROR", Data: nil})
		return
	}

	var req patchProductReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope[any]{Successful: false, ErrorCode: "VALIDATION_ERROR", Data: nil})
		return
	}

	in := domain.PatchProductInput{
		Name:        domain.OptionalString(req.Name),
		Description: domain.OptionalString(req.Description),
		Price:       domain.OptionalFloat64(req.Price),
		SalePrice:   domain.OptionalFloat64(req.SalePrice),
	}

	if err := h.uc.Patch(r.Context(), id, in); err != nil {
		writeJSON(w, httpStatusFromError(err), envelope[any]{Successful: false, ErrorCode: errorCodeFromError(err), Data: nil})
		return
	}

	writeJSON(w, http.StatusOK, envelope[any]{Successful: true, ErrorCode: "", Data: nil})
}

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	limit := parseIntQuery(r, "limit", 20)
	offset := parseIntQuery(r, "offset", 0)

	products, err := h.uc.List(r.Context(), limit, offset)
	if err != nil {
		writeJSON(w, httpStatusFromError(err), envelope[[]productDTO]{Successful: false, ErrorCode: errorCodeFromError(err), Data: nil})
		return
	}

	out := make([]productDTO, 0, len(products))
	for _, p := range products {
		out = append(out, productDTO{
			ID:          p.ID.String(),
			Name:        p.Name,
			Description: p.Description,
			Price:       p.Price,
			SalePrice:   p.SalePrice,
		})
	}
	writeJSON(w, http.StatusOK, envelope[[]productDTO]{Successful: true, ErrorCode: "", Data: &out})
}

func httpStatusFromError(err error) int {
	switch {
	case errors.Is(err, domain.ErrValidation):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}

func errorCodeFromError(err error) string {
	switch {
	case errors.Is(err, domain.ErrValidation):
		return "VALIDATION_ERROR"
	case errors.Is(err, domain.ErrNotFound):
		return "NOT_FOUND"
	default:
		return "INTERNAL_ERROR"
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func parseIntQuery(r *http.Request, key string, def int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	var n int
	if _, err := fmt.Sscanf(v, "%d", &n); err != nil {
		return def
	}
	return n
}

