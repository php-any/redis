package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type TopKInfoCmdErrMethod struct {
	source *v9src.TopKInfoCmd
}

func (h *TopKInfoCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *TopKInfoCmdErrMethod) GetName() string               { return "err" }
func (h *TopKInfoCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *TopKInfoCmdErrMethod) GetIsStatic() bool             { return true }
func (h *TopKInfoCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *TopKInfoCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *TopKInfoCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
