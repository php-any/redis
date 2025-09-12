package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type DurationCmdNameMethod struct {
	source *v9src.DurationCmd
}

func (h *DurationCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *DurationCmdNameMethod) GetName() string               { return "name" }
func (h *DurationCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *DurationCmdNameMethod) GetIsStatic() bool             { return true }
func (h *DurationCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *DurationCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *DurationCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
