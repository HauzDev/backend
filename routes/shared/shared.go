// Package shared reúne utilidades usadas pelas rotas novas: respostas de erro padronizadas,
// leitura de parâmetros e paginação. Login, perfil e permissões ficam em cada rota, dentro da transação.
package shared

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"hauz.dev/api/extra"
	"hauz.dev/api/extra/api_errors"
	"hauz.dev/api/extra/errorz"
)

func Fail(c *gin.Context, status int, code int) {
	c.JSON(status, gin.H{"code": code, "timestamp": extra.GetTime()})
}

// FailErr responde um *errorz.TypedTxErr com seu código, ou erro 6 para qualquer outro erro.
func FailErr(c *gin.Context, err error) {
	var apiErr *errorz.TypedTxErr
	if errors.As(err, &apiErr) {
		Fail(c, apiErr.Status, apiErr.Code)
		return
	}
	Fail(c, http.StatusInternalServerError, api_errors.ServerError)
}

func Err(status int, code int) error {
	return &errorz.TypedTxErr{Status: status, Code: code}
}

// BindJSON aceita body vazio (deixando v com os valores zero) e responde erro 5 para JSON inválido.
func BindJSON(c *gin.Context, v interface{}) bool {
	if c.Request.Body == nil {
		return true
	}
	err := json.NewDecoder(c.Request.Body).Decode(v)
	if err != nil && !errors.Is(err, io.EOF) {
		Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return false
	}
	return true
}

// QueryOrgID lê organization_id da query string.
func QueryOrgID(c *gin.Context) (*uint64, bool) {
	raw := c.Query("organization_id")
	if raw == "" {
		return nil, true
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		Fail(c, http.StatusBadRequest, api_errors.MissingArgs)
		return nil, false
	}
	return &id, true
}

// ParamID lê um ID numérico do caminho; responde 404 com o código informado se for inválido.
func ParamID(c *gin.Context, name string, notFoundCode int) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil || id == 0 {
		Fail(c, http.StatusNotFound, notFoundCode)
		return 0, false
	}
	return id, true
}

// MaxPageSize é o máximo de itens por página em qualquer listagem.
const MaxPageSize = 50

// MaxPage é a última página aceita: impede que page*limit estoure e vire um OFFSET negativo.
const MaxPage = 100_000

// Page lê page (a partir de 0, máximo MaxPage) e limit (padrão 20, máximo 50) da query.
func Page(c *gin.Context) (int, int) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "0"))
	if err != nil || page < 0 {
		page = 0
	}
	if page > MaxPage {
		page = MaxPage
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit < 1 {
		limit = 20
	}
	if limit > MaxPageSize {
		limit = MaxPageSize
	}
	return page, limit
}
