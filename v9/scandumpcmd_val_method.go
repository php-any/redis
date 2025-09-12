package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanDumpCmdValMethod struct {
	source *v9src.ScanDumpCmd
}

func (h *ScanDumpCmdValMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Val()
	return data.NewAnyValue(ret0), nil
}

func (h *ScanDumpCmdValMethod) GetName() string               { return "val" }
func (h *ScanDumpCmdValMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanDumpCmdValMethod) GetIsStatic() bool             { return true }
func (h *ScanDumpCmdValMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanDumpCmdValMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanDumpCmdValMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
