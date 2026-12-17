package privilege

import (
	"fmt"

	protodaemon "github.com/foohq/foojank/proto/daemon"
)

const adapterCreateName = "ADAPTER.CREATE"

// AdapterCreate is the ADAPTER.CREATE privilege.
type AdapterCreate struct{}

func parseAdapterCreate(args []string) (Privilege, error) {
	if len(args) != 0 {
		return nil, fmt.Errorf("privilege %s does not take arguments", adapterCreateName)
	}
	return AdapterCreate{}, nil
}

func (AdapterCreate) String() string {
	return adapterCreateName
}

func (AdapterCreate) Subject() (string, error) {
	return protodaemon.CreateAdapterSubject(), nil
}
