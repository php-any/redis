package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

type ClientSetMethod struct {
	source *v9src.Client
}

func (h *ClientSetMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[interface{}](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param3Temp, err := utils.ConvertFromIndex[int64](ctx, 2)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param3 := time.Duration(param3Temp) * time.Second

	ret0 := h.source.Set(ctx.GoContext(), param1, param2, param3)
	if ret0.Err() != nil {
		return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), data.NewErrorThrow(nil, ret0.Err())
	}
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientSetMethod) GetName() string            { return "set" }
func (h *ClientSetMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientSetMethod) GetIsStatic() bool          { return true }
func (h *ClientSetMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, data.String{}),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, data.NewIntValue(0), data.Int{}),
	}
}
func (h *ClientSetMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
	}
}
func (h *ClientSetMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
