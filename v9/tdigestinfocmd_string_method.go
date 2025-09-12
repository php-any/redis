package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TDigestInfoCmdStringMethod struct {
	source *v9src.TDigestInfoCmd
}

func (h *TDigestInfoCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *TDigestInfoCmdStringMethod) GetName() string               { return "string" }
func (h *TDigestInfoCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TDigestInfoCmdStringMethod) GetIsStatic() bool             { return true }
func (h *TDigestInfoCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TDigestInfoCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TDigestInfoCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
