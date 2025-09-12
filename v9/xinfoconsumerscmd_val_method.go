package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoConsumersCmdValMethod struct {
	source *v9src.XInfoConsumersCmd
}

func (h *XInfoConsumersCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoConsumersCmdValMethod) GetName() string               { return "val" }
func (h *XInfoConsumersCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoConsumersCmdValMethod) GetIsStatic() bool             { return true }
func (h *XInfoConsumersCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoConsumersCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoConsumersCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
