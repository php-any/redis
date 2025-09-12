package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type InfoCmdErrMethod struct {
	source *v9src.InfoCmd
}

func (h *InfoCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *InfoCmdErrMethod) GetName() string               { return "err" }
func (h *InfoCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *InfoCmdErrMethod) GetIsStatic() bool             { return true }
func (h *InfoCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *InfoCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *InfoCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
