package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TDigestInfoCmdNameMethod struct {
	source *v9src.TDigestInfoCmd
}

func (h *TDigestInfoCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *TDigestInfoCmdNameMethod) GetName() string               { return "name" }
func (h *TDigestInfoCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TDigestInfoCmdNameMethod) GetIsStatic() bool             { return true }
func (h *TDigestInfoCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TDigestInfoCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TDigestInfoCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
