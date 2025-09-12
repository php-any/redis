package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoConsumersCmdErrMethod struct {
	source *v9src.XInfoConsumersCmd
}

func (h *XInfoConsumersCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoConsumersCmdErrMethod) GetName() string               { return "err" }
func (h *XInfoConsumersCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoConsumersCmdErrMethod) GetIsStatic() bool             { return true }
func (h *XInfoConsumersCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoConsumersCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoConsumersCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
