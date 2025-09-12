package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanCmdValMethod struct {
	source *v9src.ScanCmd
}

func (h *ScanCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Val()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *ScanCmdValMethod) GetName() string               { return "val" }
func (h *ScanCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanCmdValMethod) GetIsStatic() bool             { return true }
func (h *ScanCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
