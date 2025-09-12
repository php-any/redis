package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanDumpCmdResultMethod struct {
	source *v9src.ScanDumpCmd
}

func (h *ScanDumpCmdResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0, ret1 := h.source.Result()
	return data.NewArrayValue([]data.Value{data.NewAnyValue(ret0), data.NewAnyValue(ret1)}), nil
}

func (h *ScanDumpCmdResultMethod) GetName() string               { return "result" }
func (h *ScanDumpCmdResultMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanDumpCmdResultMethod) GetIsStatic() bool             { return true }
func (h *ScanDumpCmdResultMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanDumpCmdResultMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanDumpCmdResultMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
