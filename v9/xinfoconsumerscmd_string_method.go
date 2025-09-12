package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoConsumersCmdStringMethod struct {
	source *v9src.XInfoConsumersCmd
}

func (h *XInfoConsumersCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoConsumersCmdStringMethod) GetName() string               { return "string" }
func (h *XInfoConsumersCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoConsumersCmdStringMethod) GetIsStatic() bool             { return true }
func (h *XInfoConsumersCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoConsumersCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoConsumersCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
