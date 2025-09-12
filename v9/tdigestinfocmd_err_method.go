package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TDigestInfoCmdErrMethod struct {
	source *v9src.TDigestInfoCmd
}

func (h *TDigestInfoCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *TDigestInfoCmdErrMethod) GetName() string               { return "err" }
func (h *TDigestInfoCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TDigestInfoCmdErrMethod) GetIsStatic() bool             { return true }
func (h *TDigestInfoCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TDigestInfoCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TDigestInfoCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
