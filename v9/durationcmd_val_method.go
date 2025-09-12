package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type DurationCmdValMethod struct {
	source *v9src.DurationCmd
}

func (h *DurationCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *DurationCmdValMethod) GetName() string               { return "val" }
func (h *DurationCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *DurationCmdValMethod) GetIsStatic() bool             { return true }
func (h *DurationCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *DurationCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *DurationCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
