//go:build e2e

package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/stretchr/testify/require"

	"github.com/thekithz/golang-api-pre-test/internal/migrations"
	producthttp "github.com/thekithz/golang-api-pre-test/internal/product/delivery/http"
	"github.com/thekithz/golang-api-pre-test/internal/product/repository/postgres"
	"github.com/thekithz/golang-api-pre-test/internal/product/usecase"
	"github.com/thekithz/golang-api-pre-test/pkg/database"
)

func TestE2E_Create_Then_Patch(t *testing.T) {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		t.Skip("DB_DSN is required for e2e tests (run: docker compose up -d db; export DB_DSN=...)")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, dsn)
	require.NoError(t, err)
	defer pool.Close()
	require.NoError(t, database.MigrateUp(ctx, pool, migrations.FS))

	repo := postgres.New(pool)
	uc := usecase.New(repo)
	h := producthttp.New(uc)

	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Get("/product", h.ListProducts)
	r.Post("/product", h.CreateProduct)
	r.Patch("/product/{id}", h.PatchProduct)

	srv := httptest.NewServer(r)
	defer srv.Close()

	// create
	createBody := map[string]any{
		"name":  "p1",
		"price": 12.5,
	}
	b, _ := json.Marshal(createBody)
	resp, err := http.Post(srv.URL+"/product", "application/json", bytes.NewReader(b))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, 200, resp.StatusCode)

	var createResp struct {
		Successful bool   `json:"successful"`
		ErrorCode  string `json:"error_code"`
		Data       *struct {
			Data1 string `json:"data1"`
			Data2 string `json:"data2"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&createResp))
	require.True(t, createResp.Successful)
	require.NotNil(t, createResp.Data)
	require.NotEmpty(t, createResp.Data.Data1)

	// list
	respList, err := http.Get(srv.URL + "/product?limit=10&offset=0")
	require.NoError(t, err)
	defer respList.Body.Close()
	require.Equal(t, 200, respList.StatusCode)

	var listResp struct {
		Successful bool   `json:"successful"`
		ErrorCode  string `json:"error_code"`
		Data       []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(respList.Body).Decode(&listResp))
	require.True(t, listResp.Successful)
	require.NotEmpty(t, listResp.Data)

	// patch: set description, omit name/price, set sale_price to null
	patchBody := map[string]any{
		"description": "hello",
		"sale_price":  nil,
	}
	pb, _ := json.Marshal(patchBody)
	req, _ := http.NewRequest(http.MethodPatch, srv.URL+"/product/"+createResp.Data.Data1, bytes.NewReader(pb))
	req.Header.Set("Content-Type", "application/json")
	resp2, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp2.Body.Close()
	require.Equal(t, 200, resp2.StatusCode)

	var patchResp struct {
		Successful bool   `json:"successful"`
		ErrorCode  string `json:"error_code"`
		Data       any    `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp2.Body).Decode(&patchResp))
	require.True(t, patchResp.Successful)
	require.Equal(t, "", patchResp.ErrorCode)
}

