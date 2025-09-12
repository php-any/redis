package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoStreamCmdErrMethod struct {
	source *v9src.XInfoStreamCmd
}

func (h *XInfoStreamCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoStreamCmdErrMethod) GetName() string               { return "err" }
func (h *XInfoStreamCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoStreamCmdErrMethod) GetIsStatic() bool             { return true }
func (h *XInfoStreamCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoStreamCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoStreamCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
