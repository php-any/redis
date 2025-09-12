package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type BFInfoCmdErrMethod struct {
	source *v9src.BFInfoCmd
}

func (h *BFInfoCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *BFInfoCmdErrMethod) GetName() string               { return "err" }
func (h *BFInfoCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *BFInfoCmdErrMethod) GetIsStatic() bool             { return true }
func (h *BFInfoCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *BFInfoCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *BFInfoCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
