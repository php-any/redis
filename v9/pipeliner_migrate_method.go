package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

type PipelinerMigrateMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerMigrateMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2, err := utils.ConvertFromIndex[string](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param3, err := utils.ConvertFromIndex[string](ctx, 2)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param4, err := utils.ConvertFromIndex[int](ctx, 3)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param5Temp, err := utils.ConvertFromIndex[int64](ctx, 4)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param5 := time.Duration(param5Temp)

	ret0 := h.source.Migrate(ctx.GoContext(), param1, param2, param3, param4, param5)
	return data.NewClassValue(NewStatusCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerMigrateMethod) GetName() string            { return "migrate" }
func (h *PipelinerMigrateMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerMigrateMethod) GetIsStatic() bool          { return true }
func (h *PipelinerMigrateMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
		node.NewParameter(nil, "param3", 2, nil, nil),
		node.NewParameter(nil, "param4", 3, nil, nil),
		node.NewParameter(nil, "param5", 4, nil, nil),
	}
}
func (h *PipelinerMigrateMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
		node.NewVariable(nil, "param3", 2, nil),
		node.NewVariable(nil, "param4", 3, nil),
		node.NewVariable(nil, "param5", 4, nil),
	}
}
func (h *PipelinerMigrateMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
