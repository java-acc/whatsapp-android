// Author: Ken <kan.zhang-cn@hotmail.com>

package iface

import "ws-go/noise"

// ICiphersStateGroup
type ICiphersStateGroup interface {
	SetCiphersStateGroup(csIn, csOut *noise.CipherState)
}
