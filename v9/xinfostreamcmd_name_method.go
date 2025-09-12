package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoStreamCmdNameMethod struct {
	source *v9src.XInfoStreamCmd
}

func (h *XInfoStreamCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoStreamCmdNameMethod) GetName() string               { return "name" }
func (h *XInfoStreamCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoStreamCmdNameMethod) GetIsStatic() bool             { return true }
func (h *XInfoStreamCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoStreamCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoStreamCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
