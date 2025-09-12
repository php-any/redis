package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ZWithKeyCmdErrMethod struct {
	source *v9src.ZWithKeyCmd
}

func (h *ZWithKeyCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *ZWithKeyCmdErrMethod) GetName() string               { return "err" }
func (h *ZWithKeyCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ZWithKeyCmdErrMethod) GetIsStatic() bool             { return true }
func (h *ZWithKeyCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ZWithKeyCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ZWithKeyCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
