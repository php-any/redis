package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanCmdStringMethod struct {
	source *v9src.ScanCmd
}

func (h *ScanCmdStringMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.String()
	return data.NewAnyValue(ret0), nil
}

func (h *ScanCmdStringMethod) GetName() string               { return "string" }
func (h *ScanCmdStringMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanCmdStringMethod) GetIsStatic() bool             { return true }
func (h *ScanCmdStringMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanCmdStringMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanCmdStringMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
