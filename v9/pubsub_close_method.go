package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type PubSubCloseMethod struct {
	source *v9src.PubSub
}

func (h *PubSubCloseMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Close()
	return data.NewAnyValue(ret0), nil
}

func (h *PubSubCloseMethod) GetName() string               { return "close" }
func (h *PubSubCloseMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *PubSubCloseMethod) GetIsStatic() bool             { return true }
func (h *PubSubCloseMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *PubSubCloseMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *PubSubCloseMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
