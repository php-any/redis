package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TDigestInfoCmdValMethod struct {
	source *v9src.TDigestInfoCmd
}

func (h *TDigestInfoCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *TDigestInfoCmdValMethod) GetName() string               { return "val" }
func (h *TDigestInfoCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TDigestInfoCmdValMethod) GetIsStatic() bool             { return true }
func (h *TDigestInfoCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TDigestInfoCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TDigestInfoCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
