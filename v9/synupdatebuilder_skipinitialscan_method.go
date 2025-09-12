package v9

import (
	"github.com/php-any/origami/data"
	v9src "github.com/redis/go-redis/v9"
)

type SynUpdateBuilderSkipInitialScanMethod struct {
	source *v9src.SynUpdateBuilder
}

func (h *SynUpdateBuilderSkipInitialScanMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	ret0 := h.source.SkipInitialScan()
	return data.NewClassValue(NewSynUpdateBuilderClassFrom(ret0), ctx), nil
}

func (h *SynUpdateBuilderSkipInitialScanMethod) GetName() string { return "skipInitialScan" }
func (h *SynUpdateBuilderSkipInitialScanMethod) GetModifier() data.Modifier {
	return data.ModifierPublic
}
func (h *SynUpdateBuilderSkipInitialScanMethod) GetIsStatic() bool          { return true }
func (h *SynUpdateBuilderSkipInitialScanMethod) GetParams() []data.GetValue { return []data.GetValue{} }
func (h *SynUpdateBuilderSkipInitialScanMethod) GetVariables() []data.Variable {
	return []data.Variable{}
}
func (h *SynUpdateBuilderSkipInitialScanMethod) GetReturnType() data.Types {
	return data.NewBaseType("void")
}
