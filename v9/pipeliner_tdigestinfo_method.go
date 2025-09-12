package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type PipelinerTDigestInfoMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerTDigestInfoMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.TDigestInfo(ctx.GoContext(), param1)
	return data.NewClassValue(NewTDigestInfoCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerTDigestInfoMethod) GetName() string            { return "tDigestInfo" }
func (h *PipelinerTDigestInfoMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerTDigestInfoMethod) GetIsStatic() bool          { return true }
func (h *PipelinerTDigestInfoMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *PipelinerTDigestInfoMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *PipelinerTDigestInfoMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
