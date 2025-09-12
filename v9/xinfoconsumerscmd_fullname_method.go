package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoConsumersCmdFullNameMethod struct {
	source *v9src.XInfoConsumersCmd
}

func (h *XInfoConsumersCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoConsumersCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *XInfoConsumersCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoConsumersCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *XInfoConsumersCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoConsumersCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoConsumersCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
