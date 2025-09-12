package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanCmdNameMethod struct {
	source *v9src.ScanCmd
}

func (h *ScanCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *ScanCmdNameMethod) GetName() string               { return "name" }
func (h *ScanCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanCmdNameMethod) GetIsStatic() bool             { return true }
func (h *ScanCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
