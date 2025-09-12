package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanCmdErrMethod struct {
	source *v9src.ScanCmd
}

func (h *ScanCmdErrMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Err()
	return data.NewAnyValue(ret0), nil
}

func (h *ScanCmdErrMethod) GetName() string               { return "err" }
func (h *ScanCmdErrMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanCmdErrMethod) GetIsStatic() bool             { return true }
func (h *ScanCmdErrMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanCmdErrMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanCmdErrMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
