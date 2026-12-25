package adapter

import "net/rpc"

type Host interface {
	GetMessages(agentID string, n int) ([][]byte, error)
	AckMessages(agentID string, n int) error
	GetRegistrations(n int) ([][]byte, error)
	AckRegistrations(n int) error
}

type GetMessagesArgs struct {
	AgentID string
	N       int
}

type AckMessagesArgs struct {
	AgentID string
	N       int
}

type GetRegistrationsArgs struct {
	N int
}

type AckRegistrationsArgs struct {
	N int
}

type HostRPCClient struct {
	cli *rpc.Client
}

func (c *HostRPCClient) GetMessages(agentID string, n int) ([][]byte, error) {
	var resp [][]byte
	err := c.cli.Call("Plugin.GetMessages", GetMessagesArgs{
		AgentID: agentID,
		N:       n,
	}, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *HostRPCClient) AckMessages(agentID string, n int) error {
	var reply struct{}
	return c.cli.Call("Plugin.AckMessages", AckMessagesArgs{
		AgentID: agentID,
		N:       n,
	}, &reply)
}

func (c *HostRPCClient) GetRegistrations(n int) ([][]byte, error) {
	var resp [][]byte
	err := c.cli.Call("Plugin.GetRegistrations", GetRegistrationsArgs{
		N: n,
	}, &resp)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

func (c *HostRPCClient) AckRegistrations(n int) error {
	var reply struct{}
	return c.cli.Call("Plugin.AckRegistrations", AckRegistrationsArgs{
		N: n,
	}, &reply)
}

type HostRPCServer struct {
	impl Host
}

func (s *HostRPCServer) GetMessages(args GetMessagesArgs, resp *[][]byte) error {
	v, err := s.impl.GetMessages(args.AgentID, args.N)
	if err != nil {
		return err
	}
	*resp = v
	return nil
}

func (s *HostRPCServer) AckMessages(args AckMessagesArgs, _ *struct{}) error {
	return s.impl.AckMessages(args.AgentID, args.N)
}

func (s *HostRPCServer) GetRegistrations(args GetRegistrationsArgs, resp *[][]byte) error {
	v, err := s.impl.GetRegistrations(args.N)
	if err != nil {
		return err
	}
	*resp = v
	return nil
}

func (s *HostRPCServer) AckRegistrations(args AckRegistrationsArgs, _ *struct{}) error {
	return s.impl.AckRegistrations(args.N)
}
