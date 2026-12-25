/*
 * huddy local fork: minimal RPCChannels implementation over basic chats.
 */

package service

import (
	"context"

	"github.com/teamgram/proto/mtproto"
	"github.com/teamgram/teamgram-server/app/bff/chats/internal/core"
)

func (s *Service) ChannelsCreateChannel(ctx context.Context, request *mtproto.TLChannelsCreateChannel) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	c.Logger.Debugf("channels.createChannel - metadata: {%s}, request: {%s}", c.MD, request)
	return c.ChannelsCreateChannel(request)
}

func (s *Service) ChannelsGetChannels(ctx context.Context, request *mtproto.TLChannelsGetChannels) (*mtproto.Messages_Chats, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelsGetChannels(request)
}

func (s *Service) ChannelsGetFullChannel(ctx context.Context, request *mtproto.TLChannelsGetFullChannel) (*mtproto.Messages_ChatFull, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelsGetFullChannel(request)
}

func (s *Service) ChannelsJoinChannel24B524C5(ctx context.Context, request *mtproto.TLChannelsJoinChannel24B524C5) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelsJoinChannel(request)
}

func (s *Service) ChannelsLeaveChannel(ctx context.Context, request *mtproto.TLChannelsLeaveChannel) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelsLeaveChannel(request)
}

func (s *Service) ChannelsInviteToChannelC9E33D54(ctx context.Context, request *mtproto.TLChannelsInviteToChannelC9E33D54) (*mtproto.Messages_InvitedUsers, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelsInviteToChannelC9E33D54(request)
}

func (s *Service) ChannelsInviteToChannel199F3A6C(ctx context.Context, request *mtproto.TLChannelsInviteToChannel199F3A6C) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelsInviteToChannel199F3A6C(request)
}

func (s *Service) ChannelsEditTitle(ctx context.Context, request *mtproto.TLChannelsEditTitle) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelsEditTitle(request)
}

func (s *Service) ChannelsEditAbout(ctx context.Context, request *mtproto.TLChannelsEditAbout) (*mtproto.Bool, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelsEditAbout(request)
}

func (s *Service) ChannelsDeleteChannel(ctx context.Context, request *mtproto.TLChannelsDeleteChannel) (*mtproto.Updates, error) {
	c := core.New(ctx, s.svcCtx)
	return c.ChannelsDeleteChannel(request)
}

func (s *Service) ChannelsGetAdminedPublicChannels(ctx context.Context, request *mtproto.TLChannelsGetAdminedPublicChannels) (*mtproto.Messages_Chats, error) {
	return mtproto.MakeTLMessagesChats(&mtproto.Messages_Chats{
		Chats: []*mtproto.Chat{},
	}).To_Messages_Chats(), nil
}
