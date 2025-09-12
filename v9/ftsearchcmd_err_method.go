package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTSearchCmdErrMethod struct {
	source *v9src.FTSearchCmd
}

func (h *FTSearchCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *FTSearchCmdErrMethod) GetName() string               { return "err" }
func (h *FTSearchCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTSearchCmdErrMethod) GetIsStatic() bool             { return true }
func (h *FTSearchCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTSearchCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTSearchCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
