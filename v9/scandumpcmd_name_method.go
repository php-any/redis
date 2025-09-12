package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanDumpCmdNameMethod struct {
	source *v9src.ScanDumpCmd
}

func (h *ScanDumpCmdNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.Name()
	return data.NewAnyValue(ret0), nil
}

func (h *ScanDumpCmdNameMethod) GetName() string               { return "name" }
func (h *ScanDumpCmdNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanDumpCmdNameMethod) GetIsStatic() bool             { return true }
func (h *ScanDumpCmdNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanDumpCmdNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanDumpCmdNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
