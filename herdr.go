package main

import (
	"encoding/json"
	"fmt"
	"net"
	"time"
)

type herdrSocket string

func (s herdrSocket) call(method string, params, result any) error {
	const timeout = 10 * time.Second
	conn, err := net.DialTimeout("unix", string(s), timeout)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return err
	}

	request := map[string]any{"id": source, "method": method, "params": params}
	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	var reply struct {
		Result json.RawMessage                 `json:"result"`
		Error  *struct{ Code, Message string } `json:"error"`
	}
	if err := json.NewDecoder(conn).Decode(&reply); err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	if reply.Error != nil {
		return fmt.Errorf("%s: %s: %s", method, reply.Error.Code, reply.Error.Message)
	}
	if result != nil {
		return json.Unmarshal(reply.Result, result)
	}
	return nil
}

func (s herdrSocket) syncGroups(rules []rule) error {
	var list struct{ Workspaces []workspace }
	if err := s.call("workspace.list", struct{}{}, &list); err != nil {
		return err
	}

	changes := planChanges(list.Workspaces, rules)
	if len(changes.moveOrder) != 0 {
		params := map[string][]string{"workspace_ids": changes.moveOrder}
		if err := s.call("workspace.move_block", params, nil); err != nil {
			return err
		}
	}
	for _, h := range changes.headers {
		params := map[string]any{
			"workspace_id": h.workspaceID,
			"source":       source,
			"tokens":       map[string]*string{token: h.label},
		}
		if err := s.call("workspace.report_metadata", params, nil); err != nil {
			return err
		}
	}
	return nil
}
