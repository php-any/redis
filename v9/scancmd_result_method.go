package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanCmdResultMethod struct {
	source *v9src.ScanCmd
}

func (h *ScanCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1, ret2 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1), data.NewAnyValue(ret2)}), nil
}

func (h *ScanCmdResultMethod) GetName() string               { return "result" }
func (h *ScanCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanCmdResultMethod) GetIsStatic() bool             { return true }
func (h *ScanCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
