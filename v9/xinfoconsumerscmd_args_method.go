package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoConsumersCmdArgsMethod struct {
	source *v9src.XInfoConsumersCmd
}

func (h *XInfoConsumersCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoConsumersCmdArgsMethod) GetName() string               { return "args" }
func (h *XInfoConsumersCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoConsumersCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *XInfoConsumersCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoConsumersCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoConsumersCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
