package privilege

import (
	"fmt"

	protodaemon "github.com/foohq/foojank/proto/daemon"
)

const adapterListName = "ADAPTER.LIST"

// AdapterList is the ADAPTER.LIST privilege.
type AdapterList struct{}

func parseAdapterList(args []string) (Privilege, error) {
	if len(args) != 0 {
		return nil, fmt.Errorf("privilege %s does not take arguments", adapterListName)
	}
	return AdapterList{}, nil
}

func (AdapterList) String() string {
	return adapterListName
}

func (AdapterList) Subject() (string, error) {
	return protodaemon.ListAdaptersSubject(), nil
}
