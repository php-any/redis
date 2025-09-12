package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type LimiterReportResultMethod struct {
	source v9src.Limiter
}

func (h *LimiterReportResultMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[error](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	h.source.ReportResult(param0)
	return nil, nil
}

func (h *LimiterReportResultMethod) GetName() string            { return "reportResult" }
func (h *LimiterReportResultMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *LimiterReportResultMethod) GetIsStatic() bool          { return true }
func (h *LimiterReportResultMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *LimiterReportResultMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *LimiterReportResultMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
