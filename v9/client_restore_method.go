package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

type ClientRestoreMethod struct {
	source *v9src.Client
}

func (h *ClientRestoreMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2Temp, err := utils.ConvertFromIndex[int64](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2 := time.Duration(param2Temp)
	param3, err := utils.ConvertFromIndex[string](ctx, 2)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.Restore(ctx.GoContext(), param1, param2, param3)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *ClientRestoreMethod) GetName() string            { return "restore" }
func (h *ClientRestoreMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ClientRestoreMethod) GetIsStatic() bool          { return true }
func (h *ClientRestoreMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
	}
}
func (h *ClientRestoreMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
	}
}
func (h *ClientRestoreMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
