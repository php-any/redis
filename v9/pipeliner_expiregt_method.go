package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
	"time"
)

type PipelinerExpireGTMethod struct {
	source v9src.Pipeliner
}

func (h *PipelinerExpireGTMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2Temp, err := utils.ConvertFromIndex[int64](ctx, 1)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}
	param2 := time.Duration(param2Temp)

	ret0 := h.source.ExpireGT(ctx.GoContext(), param1, param2)
	return data.NewClassValue(NewBoolCmdClassFrom(ret0), ctx), nil
}

func (h *PipelinerExpireGTMethod) GetName() string            { return "expireGT" }
func (h *PipelinerExpireGTMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *PipelinerExpireGTMethod) GetIsStatic() bool          { return true }
func (h *PipelinerExpireGTMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
		node.NewParameter(nil, "param2", 1, nil, nil),
	}
}
func (h *PipelinerExpireGTMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
		node.NewVariable(nil, "param2", 1, nil),
	}
}
func (h *PipelinerExpireGTMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
