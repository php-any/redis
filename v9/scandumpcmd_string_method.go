package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanDumpCmdStringMethod struct {
	source *v9src.ScanDumpCmd
}

func (h *ScanDumpCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *ScanDumpCmdStringMethod) GetName() string               { return "string" }
func (h *ScanDumpCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanDumpCmdStringMethod) GetIsStatic() bool             { return true }
func (h *ScanDumpCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanDumpCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanDumpCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
