package privilege

import (
	"fmt"

	protodaemon "github.com/foohq/foojank/proto/daemon"
)

const adapterGetName = "ADAPTER.GET"

// AdapterGet is the ADAPTER.GET privilege.
type AdapterGet struct{}

func parseAdapterGet(args []string) (Privilege, error) {
	if len(args) != 0 {
		return nil, fmt.Errorf("privilege %s does not take arguments", adapterGetName)
	}
	return AdapterGet{}, nil
}

func (AdapterGet) String() string {
	return adapterGetName
}

func (AdapterGet) Subject() (string, error) {
	return protodaemon.GetAdapterSubject(), nil
}
