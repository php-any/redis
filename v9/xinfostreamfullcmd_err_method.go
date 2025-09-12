package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoStreamFullCmdErrMethod struct {
	source *v9src.XInfoStreamFullCmd
}

func (h *XInfoStreamFullCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoStreamFullCmdErrMethod) GetName() string               { return "err" }
func (h *XInfoStreamFullCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoStreamFullCmdErrMethod) GetIsStatic() bool             { return true }
func (h *XInfoStreamFullCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoStreamFullCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoStreamFullCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
