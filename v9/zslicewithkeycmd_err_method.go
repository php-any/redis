package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZSliceWithKeyCmdErrMethod struct {
	source *v9src.ZSliceWithKeyCmd
}

func (h *ZSliceWithKeyCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *ZSliceWithKeyCmdErrMethod) GetName() string               { return "err" }
func (h *ZSliceWithKeyCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZSliceWithKeyCmdErrMethod) GetIsStatic() bool             { return true }
func (h *ZSliceWithKeyCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZSliceWithKeyCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZSliceWithKeyCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
