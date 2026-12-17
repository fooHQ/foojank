package privilege

import (
	"fmt"

	protodaemon "github.com/foohq/foojank/proto/daemon"
)

const adapterDeleteName = "ADAPTER.DELETE"

// AdapterDelete is the ADAPTER.DELETE privilege.
type AdapterDelete struct{}

func parseAdapterDelete(args []string) (Privilege, error) {
	if len(args) != 0 {
		return nil, fmt.Errorf("privilege %s does not take arguments", adapterDeleteName)
	}
	return AdapterDelete{}, nil
}

func (AdapterDelete) String() string {
	return adapterDeleteName
}

func (AdapterDelete) Subject() (string, error) {
	return protodaemon.DeleteAdapterSubject(), nil
}
