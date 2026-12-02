// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package types

// DONTCOVER

import (
	sdkerrors "cosmossdk.io/errors"
)

// x/chainmain module sentinel errors
var (
	ErrSample = sdkerrors.Register(ModuleName, 1100, "sample error")
)
