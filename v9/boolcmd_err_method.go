package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BoolCmdErrMethod struct {
	source *v9src.BoolCmd
}

func (h *BoolCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *BoolCmdErrMethod) GetName() string               { return "err" }
func (h *BoolCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BoolCmdErrMethod) GetIsStatic() bool             { return true }
func (h *BoolCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BoolCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BoolCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
