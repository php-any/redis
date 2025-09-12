package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZSliceWithKeyCmdStringMethod struct {
	source *v9src.ZSliceWithKeyCmd
}

func (h *ZSliceWithKeyCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *ZSliceWithKeyCmdStringMethod) GetName() string               { return "string" }
func (h *ZSliceWithKeyCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZSliceWithKeyCmdStringMethod) GetIsStatic() bool             { return true }
func (h *ZSliceWithKeyCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZSliceWithKeyCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZSliceWithKeyCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
