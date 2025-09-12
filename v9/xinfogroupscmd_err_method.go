package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type XInfoGroupsCmdErrMethod struct {
	source *v9src.XInfoGroupsCmd
}

func (h *XInfoGroupsCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *XInfoGroupsCmdErrMethod) GetName() string               { return "err" }
func (h *XInfoGroupsCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *XInfoGroupsCmdErrMethod) GetIsStatic() bool             { return true }
func (h *XInfoGroupsCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *XInfoGroupsCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *XInfoGroupsCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
