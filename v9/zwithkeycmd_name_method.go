package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZWithKeyCmdNameMethod struct {
	source *v9src.ZWithKeyCmd
}

func (h *ZWithKeyCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *ZWithKeyCmdNameMethod) GetName() string               { return "name" }
func (h *ZWithKeyCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZWithKeyCmdNameMethod) GetIsStatic() bool             { return true }
func (h *ZWithKeyCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZWithKeyCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZWithKeyCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
