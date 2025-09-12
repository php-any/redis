package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZSliceWithKeyCmdArgsMethod struct {
	source *v9src.ZSliceWithKeyCmd
}

func (h *ZSliceWithKeyCmdArgsMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Args()
	return data.NewAnyValue(ret0), nil
}

func (h *ZSliceWithKeyCmdArgsMethod) GetName() string               { return "args" }
func (h *ZSliceWithKeyCmdArgsMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZSliceWithKeyCmdArgsMethod) GetIsStatic() bool             { return true }
func (h *ZSliceWithKeyCmdArgsMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZSliceWithKeyCmdArgsMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZSliceWithKeyCmdArgsMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
