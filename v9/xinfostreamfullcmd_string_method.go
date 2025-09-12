package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoStreamFullCmdStringMethod struct {
	source *v9src.XInfoStreamFullCmd
}

func (h *XInfoStreamFullCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoStreamFullCmdStringMethod) GetName() string               { return "string" }
func (h *XInfoStreamFullCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoStreamFullCmdStringMethod) GetIsStatic() bool             { return true }
func (h *XInfoStreamFullCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoStreamFullCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoStreamFullCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
