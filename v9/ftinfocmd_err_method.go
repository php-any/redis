package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type FTInfoCmdErrMethod struct {
	source *v9src.FTInfoCmd
}

func (h *FTInfoCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *FTInfoCmdErrMethod) GetName() string               { return "err" }
func (h *FTInfoCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *FTInfoCmdErrMethod) GetIsStatic() bool             { return true }
func (h *FTInfoCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *FTInfoCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *FTInfoCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
