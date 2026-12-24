// Copyright (c) 2026 Adam Ousmer. All rights reserved.
// Proprietary. No license granted. See LICENSE.md.

package rpc

import (
	"context"

	"ItsBagelBot/app/twitch/outgress/internal/twitch"
	domainrpc "ItsBagelBot/internal/domain/rpc"
	outgressrpc "ItsBagelBot/internal/domain/rpc/outgress"
	"ItsBagelBot/pkg/monitor"

	"go.uber.org/zap"
)

func (m *Manage) handleExtensionViewer(_ context.Context, req outgressrpc.ExtensionTokenRequest) outgressrpc.ExtensionViewerReply {
	viewer, err := m.extension.Viewer(twitch.ExtensionToken(req.Token))
	return outgressrpc.ExtensionViewerReply{
		ChannelID: viewer.ChannelID, ViewerID: viewer.OpaqueUserID, Refusal: extensionRefusal(err),
	}
}

func (m *Manage) handleExtensionReceipt(ctx context.Context, req outgressrpc.ExtensionTokenRequest) outgressrpc.ExtensionReceiptReply {
	receipt, err := m.extension.Receipt(twitch.ExtensionToken(req.Token))
	if err != nil {
		return outgressrpc.ExtensionReceiptReply{Refusal: extensionRefusal(err)}
	}
	return outgressrpc.ExtensionReceiptReply{
		TransactionID: receipt.TransactionID, SKU: receipt.Product.SKU, DisplayName: m.giverName(ctx, receipt.UserID),
	}
}

// The Bits are already used: a failed lookup must not refuse the receipt.
func (m *Manage) giverName(ctx context.Context, userID string) string {
	user, _, err := m.twitch.LookupUser(m.withLookupBudget(ctx, twitch.IdentityApp), userID, "")
	if err != nil {
		monitor.TxnLogger(ctx, m.log).Warn("bits receipt name lookup failed", zap.Error(err))
	}
	return user.DisplayName
}

func extensionRefusal(err error) domainrpc.Refusal {
	return domainrpc.Fail(err,
		domainrpc.Is(twitch.ErrNoExtensionKey, domainrpc.CodeUnavailable),
		domainrpc.Is(twitch.ErrExtensionToken, domainrpc.CodeForbidden))
}
