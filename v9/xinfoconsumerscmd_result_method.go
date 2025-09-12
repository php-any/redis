package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoConsumersCmdResultMethod struct {
	source *v9src.XInfoConsumersCmd
}

func (h *XInfoConsumersCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *XInfoConsumersCmdResultMethod) GetName() string               { return "result" }
func (h *XInfoConsumersCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoConsumersCmdResultMethod) GetIsStatic() bool             { return true }
func (h *XInfoConsumersCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoConsumersCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoConsumersCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
