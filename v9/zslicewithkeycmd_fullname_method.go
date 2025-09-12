package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZSliceWithKeyCmdFullNameMethod struct {
	source *v9src.ZSliceWithKeyCmd
}

func (h *ZSliceWithKeyCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *ZSliceWithKeyCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *ZSliceWithKeyCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZSliceWithKeyCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *ZSliceWithKeyCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZSliceWithKeyCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZSliceWithKeyCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
