package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoStreamCmdStringMethod struct {
	source *v9src.XInfoStreamCmd
}

func (h *XInfoStreamCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoStreamCmdStringMethod) GetName() string               { return "string" }
func (h *XInfoStreamCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoStreamCmdStringMethod) GetIsStatic() bool             { return true }
func (h *XInfoStreamCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoStreamCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoStreamCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
