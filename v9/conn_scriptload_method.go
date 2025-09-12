package v9

import (
	"fmt"
	"github.com/php-any/generator/utils"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

type ConnScriptLoadMethod struct {
	source *v9src.Conn
}

func (h *ConnScriptLoadMethod) Call(ctx data.Context) (data.GetValue, data.Control) {
	param1, err := utils.ConvertFromIndex[string](ctx, 0)
	if err != nil {
		return nil, data.NewErrorThrow(nil, fmt.Errorf("参数转换失败: %v", err))
	}

	ret0 := h.source.ScriptLoad(ctx.GoContext(), param1)
	return data.NewClassValue(NewStringCmdClassFrom(ret0), ctx), nil
}

func (h *ConnScriptLoadMethod) GetName() string            { return "scriptLoad" }
func (h *ConnScriptLoadMethod) GetModifier() data.Modifier { return data.ModifierPublic }
func (h *ConnScriptLoadMethod) GetIsStatic() bool          { return true }
func (h *ConnScriptLoadMethod) GetParams() []data.GetValue {
	return []data.GetValue{
		node.NewParameter(nil, "param1", 0, nil, nil),
	}
}
func (h *ConnScriptLoadMethod) GetVariables() []data.Variable {
	return []data.Variable{
		node.NewVariable(nil, "param1", 0, nil),
	}
}
func (h *ConnScriptLoadMethod) GetReturnType() data.Types { return data.NewBaseType("void") }
