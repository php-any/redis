package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type MessageStringMethod struct {
	source *v9src.Message
}

func (h *MessageStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *MessageStringMethod) GetName() string               { return "string" }
func (h *MessageStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *MessageStringMethod) GetIsStatic() bool             { return true }
func (h *MessageStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *MessageStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *MessageStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
