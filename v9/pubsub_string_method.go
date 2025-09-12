package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PubSubStringMethod struct {
	source *v9src.PubSub
}

func (h *PubSubStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *PubSubStringMethod) GetName() string               { return "string" }
func (h *PubSubStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *PubSubStringMethod) GetIsStatic() bool             { return true }
func (h *PubSubStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *PubSubStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *PubSubStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
