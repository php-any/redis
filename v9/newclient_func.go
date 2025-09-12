package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type NewClientFunction struct{}

func NewNewClientFunction() data.FuncStmt {
	return &NewClientFunction{}
}

func (h *NewClientFunction) Call(ctx data.Context) (data.GetValue, data.Control) {
	param0, err := utils.ConvertFromIndex[*v9src.Options](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := v9src.NewClient(param0)
	return data.NewClassValue(NewClientClassFrom(ret0), ctx), nil
}

func (h *NewClientFunction) GetName() string   { return "redis\\NewClient" }
func (h *NewClientFunction) GetIsStatic() bool { return false }
func (h *NewClientFunction) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param0", 0, nil, nil),
	}
}
func (h *NewClientFunction) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param0", 0, nil),
	}
}
func (h *NewClientFunction) GetReturnType() data.Types { return nil }
