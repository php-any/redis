package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoConsumersCmdNameMethod struct {
	source *v9src.XInfoConsumersCmd
}

func (h *XInfoConsumersCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoConsumersCmdNameMethod) GetName() string               { return "name" }
func (h *XInfoConsumersCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoConsumersCmdNameMethod) GetIsStatic() bool             { return true }
func (h *XInfoConsumersCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoConsumersCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoConsumersCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
