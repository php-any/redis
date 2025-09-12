package v9

import (
	"errors"
	"github.com/php-any/origami/data"
	"github.com/php-any/origami/node"
	v9src "github.com/redis/go-redis/v9"
)

func NewPubSubClass() data.ClassStmt {
	return &PubSubClass{
		source:                   nil,
		unsubscribe:              &PubSubUnsubscribeMethod{source: nil},
		channelSize:              &PubSubChannelSizeMethod{source: nil},
		pUnsubscribe:             &PubSubPUnsubscribeMethod{source: nil},
		receive:                  &PubSubReceiveMethod{source: nil},
		ping:                     &PubSubPingMethod{source: nil},
		close:                    &PubSubCloseMethod{source: nil},
		sSubscribe:               &PubSubSSubscribeMethod{source: nil},
		channel:                  &PubSubChannelMethod{source: nil},
		sUnsubscribe:             &PubSubSUnsubscribeMethod{source: nil},
		string:                   &PubSubStringMethod{source: nil},
		channelWithSubscriptions: &PubSubChannelWithSubscriptionsMethod{source: nil},
		receiveTimeout:           &PubSubReceiveTimeoutMethod{source: nil},
		subscribe:                &PubSubSubscribeMethod{source: nil},
		pSubscribe:               &PubSubPSubscribeMethod{source: nil},
		receiveMessage:           &PubSubReceiveMessageMethod{source: nil},
	}
}

func NewPubSubClassFrom(source *v9src.PubSub) data.ClassStmt {
	return &PubSubClass{
		source:                   source,
		close:                    &PubSubCloseMethod{source: source},
		pUnsubscribe:             &PubSubPUnsubscribeMethod{source: source},
		sUnsubscribe:             &PubSubSUnsubscribeMethod{source: source},
		channelSize:              &PubSubChannelSizeMethod{source: source},
		channelWithSubscriptions: &PubSubChannelWithSubscriptionsMethod{source: source},
		pSubscribe:               &PubSubPSubscribeMethod{source: source},
		ping:                     &PubSubPingMethod{source: source},
		receiveTimeout:           &PubSubReceiveTimeoutMethod{source: source},
		channel:                  &PubSubChannelMethod{source: source},
		receive:                  &PubSubReceiveMethod{source: source},
		receiveMessage:           &PubSubReceiveMessageMethod{source: source},
		sSubscribe:               &PubSubSSubscribeMethod{source: source},
		subscribe:                &PubSubSubscribeMethod{source: source},
		unsubscribe:              &PubSubUnsubscribeMethod{source: source},
		string:                   &PubSubStringMethod{source: source},
	}
}

type PubSubClass struct {
	node.Node
	source                   *v9src.PubSub
	ping                     data.Method
	sUnsubscribe             data.Method
	string                   data.Method
	close                    data.Method
	receive                  data.Method
	sSubscribe               data.Method
	pUnsubscribe             data.Method
	channel                  data.Method
	pSubscribe               data.Method
	receiveMessage           data.Method
	channelSize              data.Method
	subscribe                data.Method
	channelWithSubscriptions data.Method
	unsubscribe              data.Method
	receiveTimeout           data.Method
}

func (s *PubSubClass) GetValue(ctx data.Context) (data.GetValue, data.Control) {
	return data.NewProxyValue(NewPubSubClassFrom(&v9src.PubSub{}), ctx.CreateBaseContext()), nil
}

func (s *PubSubClass) GetName() string         { return "redis\\PubSub" }
func (s *PubSubClass) GetExtend() *string      { return nil }
func (s *PubSubClass) GetImplements() []string { return nil }
func (s *PubSubClass) AsString() string        { return "PubSub{}" }
func (s *PubSubClass) GetSource() any          { return s.source }
func (s *PubSubClass) GetMethod(name string) (data.Method, bool) {
	switch name {
	case "receiveMessage":
		return s.receiveMessage, true
	case "channelWithSubscriptions":
		return s.channelWithSubscriptions, true
	case "sUnsubscribe":
		return s.sUnsubscribe, true
	case "channel":
		return s.channel, true
	case "subscribe":
		return s.subscribe, true
	case "pSubscribe":
		return s.pSubscribe, true
	case "receiveTimeout":
		return s.receiveTimeout, true
	case "unsubscribe":
		return s.unsubscribe, true
	case "receive":
		return s.receive, true
	case "ping":
		return s.ping, true
	case "sSubscribe":
		return s.sSubscribe, true
	case "close":
		return s.close, true
	case "pUnsubscribe":
		return s.pUnsubscribe, true
	case "channelSize":
		return s.channelSize, true
	case "string":
		return s.string, true
	}
	return nil, false
}

func (s *PubSubClass) GetMethods() []data.Method {
	return []data.Method{
		s.channelWithSubscriptions,
		s.receiveTimeout,
		s.subscribe,
		s.channelSize,
		s.receive,
		s.close,
		s.channel,
		s.pSubscribe,
		s.pUnsubscribe,
		s.sUnsubscribe,
		s.unsubscribe,
		s.sSubscribe,
		s.string,
		s.ping,
		s.receiveMessage,
	}
}

func (s *PubSubClass) GetConstruct() data.Method { return nil }

func (s *PubSubClass) GetProperty(name string) (data.Property, bool) {
	switch name {
	}
	return nil, false
}

func (s *PubSubClass) GetProperties() map[string]data.Property {
	return map[string]data.Property{}
}

func (s *PubSubClass) SetProperty(name string, value data.Value) data.Control {
	if s.source == nil {
		return data.NewErrorThrow(nil, errors.New("无法设置属性，source 为 nil"))
	}

	switch name {
	default:
		return data.NewErrorThrow(nil, errors.New("属性不存在: "+name))
	}
}
