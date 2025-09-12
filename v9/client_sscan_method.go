package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ClientSScanMethod struct {
	source *v9src.Client
}

func (h *ClientSScanMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[uint64](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param3, err := utils.ConvertFromIndex[string](ctx, 2)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param4, err := utils.ConvertFromIndex[int64](ctx, 3)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.SScan(ctx.GoContext(), param1, param2, param3, param4)
	return data.NewClassValue(NewScanCmdClassFrom(ret0), ctx), nil
}

func (h *ClientSScanMethod) GetName() string            { return "sScan" }
func (h *ClientSScanMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientSScanMethod) GetIsStatic() bool          { return true }
func (h *ClientSScanMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
		node.NewParameter(nil, "param4", 3, nil, nil),
	}
}
func (h *ClientSScanMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
		node.NewVariable(nil, "param4", 3, nil),
	}
}
func (h *ClientSScanMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
