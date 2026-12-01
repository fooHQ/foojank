package adapter

import "net/rpc"

type Gateway interface {
	GetMessages(agentID string, n int) ([][]byte, error)
	AckMessages(agentID string, n int) error
}

type getMessagesArgs struct {
	AgentID string
	N       int
}

type ackMessagesArgs struct {
	AgentID string
	N       int
}

type GatewayRPCClient struct {
	cli *rpc.Client
}

func (c *GatewayRPCClient) GetMessages(agentID string, n int) ([][]byte, error) {
	var resp [][]byte
	err := c.cli.Call("Plugin.GetMessages", getMessagesArgs{
		AgentID: agentID,
		N:       n,
	}, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *GatewayRPCClient) AckMessages(agentID string, n int) error {
	var reply struct{}
	return c.cli.Call("Plugin.AckMessages", ackMessagesArgs{
		AgentID: agentID,
		N:       n,
	}, &reply)
}

type GatewayRPCServer struct {
	impl Gateway
}

func (s *GatewayRPCServer) GetMessages(args getMessagesArgs, resp *[][]byte) error {
	v, err := s.impl.GetMessages(args.AgentID, args.N)
	if err != nil {
		return err
	}
	*resp = v
	return nil
}

func (s *GatewayRPCServer) AckMessages(args ackMessagesArgs, _ *struct{}) error {
	return s.impl.AckMessages(args.AgentID, args.N)
}
