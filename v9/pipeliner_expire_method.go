package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

type PipelinerExpireMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerExpireMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2Temp, err := utils.ConvertFromIndex[int64](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2 := time.Duration(param2Temp)

	ret0 := h.source.Expire(ctx.GoContext(), param1, param2)
	return data.NewClassValue(NewBoolCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerExpireMethod) GetName() string            { return "expire" }
func (h *PipelinerExpireMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerExpireMethod) GetIsStatic() bool          { return true }
func (h *PipelinerExpireMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *PipelinerExpireMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *PipelinerExpireMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
