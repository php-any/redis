package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZWithKeyCmdStringMethod struct {
	source *v9src.ZWithKeyCmd
}

func (h *ZWithKeyCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *ZWithKeyCmdStringMethod) GetName() string               { return "string" }
func (h *ZWithKeyCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZWithKeyCmdStringMethod) GetIsStatic() bool             { return true }
func (h *ZWithKeyCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZWithKeyCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZWithKeyCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
