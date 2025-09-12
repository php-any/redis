package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type ScanCmdFullNameMethod struct {
	source *v9src.ScanCmd
}

func (h *ScanCmdFullNameMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.FullName()
	return data.NewAnyValue(ret0), nil
}

func (h *ScanCmdFullNameMethod) GetName() string               { return "fullName" }
func (h *ScanCmdFullNameMethod) GetModifier() data.Modifier    { return data.ModifierPublic }
func (h *ScanCmdFullNameMethod) GetIsStatic() bool             { return true }
func (h *ScanCmdFullNameMethod) GetParams() []data.GetValue    { return []data.GetValue{} }
func (h *ScanCmdFullNameMethod) GetVariables() []data.Variable { return []data.Variable{} }
func (h *ScanCmdFullNameMethod) GetReturnType() data.Types     { return data.NewBaseType("void") }
