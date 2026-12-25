/*
 * huddy local fork: minimal channels.* core handlers over basic chats.
 */

package core

import (
	"time"

	"github.com/teamgram/proto/mtproto"
	msgpb "github.com/teamgram/teamgram-server/app/messenger/msg/msg/msg"
	chatpb "github.com/teamgram/teamgram-server/app/service/biz/chat/chat"
)

func inputChannelToChatId(channel *mtproto.InputChannel) int64 {
	if channel == nil {
		return 0
	}
	return channel.GetChannelId()
}

func (c *ChatsCore) ChannelsCreateChannel(in *mtproto.TLChannelsCreateChannel) (*mtproto.Updates, error) {
	if in.GetTitle() == "" {
		err := mtproto.ErrChatTitleEmpty
		c.Logger.Errorf("channels.createChannel - error: %v", err)
		return nil, err
	}

	chat, err := c.svcCtx.Dao.ChatClient.Client().ChatCreateChat2(c.ctx, &chatpb.TLChatCreateChat2{
		CreatorId:  c.MD.UserId,
		UserIdList: []int64{},
		Title:      in.GetTitle(),
	})
	if err != nil {
		c.Logger.Errorf("channels.createChannel - error: %v", err)
		return nil, err
	}

	if in.GetAbout() != "" {
		_, _ = c.svcCtx.Dao.ChatClient.Client().ChatEditChatAbout(c.ctx, &chatpb.TLChatEditChatAbout{
			ChatId:     chat.Chat.Id,
			EditUserId: c.MD.UserId,
			About:      in.GetAbout(),
		})
	}

	outMessage := msgpb.MakeTLOutboxMessage(&msgpb.OutboxMessage{
		NoWebpage:  true,
		Background: false,
		RandomId:   time.Now().UnixNano(),
		Message: mtproto.MakeTLMessageService(&mtproto.Message{
			Out:    true,
			Id:     0,
			FromId: mtproto.MakePeerUser(c.MD.UserId),
			PeerId: mtproto.MakePeerChat(chat.Chat.Id),
			Date:   int32(time.Now().Unix()),
			Action: mtproto.MakeTLMessageActionChannelCreate(&mtproto.MessageAction{
				Title: in.GetTitle(),
			}).To_MessageAction(),
		}).To_Message(),
	}).To_OutboxMessage()

	rValue, err := c.svcCtx.Dao.MsgClient.MsgSendMessageV2(c.ctx, &msgpb.TLMsgSendMessageV2{
		UserId:    c.MD.UserId,
		AuthKeyId: c.MD.PermAuthKeyId,
		PeerType:  mtproto.PEER_CHAT,
		PeerId:    chat.Chat.Id,
		Message:   []*msgpb.OutboxMessage{outMessage},
	})
	if err != nil {
		c.Logger.Errorf("channels.createChannel - error: %v", err)
		return nil, err
	}
	return rValue, nil
}

func (c *ChatsCore) ChannelsGetChannels(in *mtproto.TLChannelsGetChannels) (*mtproto.Messages_Chats, error) {
	idList := make([]int64, 0, len(in.GetId()))
	for _, ch := range in.GetId() {
		if id := inputChannelToChatId(ch); id > 0 {
			idList = append(idList, id)
		}
	}
	if len(idList) == 0 {
		return mtproto.MakeTLMessagesChats(&mtproto.Messages_Chats{Chats: []*mtproto.Chat{}}).To_Messages_Chats(), nil
	}
	chats, err := c.svcCtx.Dao.ChatClient.Client().ChatGetChatListByIdList(c.ctx, &chatpb.TLChatGetChatListByIdList{IdList: idList})
	if err != nil {
		c.Logger.Errorf("channels.getChannels - error: %v", err)
		return nil, err
	}
	return mtproto.MakeTLMessagesChats(&mtproto.Messages_Chats{Chats: chats.GetChatListByIdList(c.MD.UserId, idList...)}).To_Messages_Chats(), nil
}

func (c *ChatsCore) ChannelsGetFullChannel(in *mtproto.TLChannelsGetFullChannel) (*mtproto.Messages_ChatFull, error) {
	return c.MessagesGetFullChat(&mtproto.TLMessagesGetFullChat{ChatId: inputChannelToChatId(in.GetChannel())})
}

func (c *ChatsCore) ChannelsJoinChannel(in *mtproto.TLChannelsJoinChannel24B524C5) (*mtproto.Updates, error) {
	chatId := inputChannelToChatId(in.GetChannel())
	return c.addChatUser(chatId, &mtproto.InputUser{UserId: c.MD.UserId}, 0)
}

func (c *ChatsCore) ChannelsLeaveChannel(in *mtproto.TLChannelsLeaveChannel) (*mtproto.Updates, error) {
	chatId := inputChannelToChatId(in.GetChannel())
	_, err := c.svcCtx.Dao.ChatClient.Client().ChatDeleteChatUser(c.ctx, &chatpb.TLChatDeleteChatUser{
		ChatId:       chatId,
		OperatorId:   c.MD.UserId,
		DeleteUserId: c.MD.UserId,
	})
	if err != nil {
		c.Logger.Errorf("channels.leaveChannel - error: %v", err)
		return nil, err
	}
	return mtproto.MakeTLUpdates(&mtproto.Updates{}).To_Updates(), nil
}

func (c *ChatsCore) ChannelsInviteToChannelC9E33D54(in *mtproto.TLChannelsInviteToChannelC9E33D54) (*mtproto.Messages_InvitedUsers, error) {
	chatId := inputChannelToChatId(in.GetChannel())
	var last *mtproto.Updates
	for _, u := range in.GetUsers() {
		if u == nil {
			continue
		}
		upd, err := c.addChatUser(chatId, u, 0)
		if err != nil {
			c.Logger.Errorf("channels.inviteToChannel - error: %v", err)
			continue
		}
		last = upd
	}
	if last == nil {
		last = mtproto.MakeTLUpdates(&mtproto.Updates{}).To_Updates()
	}
	return mtproto.MakeTLMessagesInvitedUsers(&mtproto.Messages_InvitedUsers{
		Updates:         last,
		MissingInvitees: []*mtproto.MissingInvitee{},
	}).To_Messages_InvitedUsers(), nil
}

func (c *ChatsCore) ChannelsInviteToChannel199F3A6C(in *mtproto.TLChannelsInviteToChannel199F3A6C) (*mtproto.Updates, error) {
	chatId := inputChannelToChatId(in.GetChannel())
	for _, u := range in.GetUsers() {
		if u == nil {
			continue
		}
		return c.addChatUser(chatId, u, 0)
	}
	return mtproto.MakeTLUpdates(&mtproto.Updates{}).To_Updates(), nil
}

func (c *ChatsCore) ChannelsEditTitle(in *mtproto.TLChannelsEditTitle) (*mtproto.Updates, error) {
	return c.MessagesEditChatTitle(&mtproto.TLMessagesEditChatTitle{ChatId: inputChannelToChatId(in.GetChannel()), Title: in.GetTitle()})
}

func (c *ChatsCore) ChannelsDeleteChannel(in *mtproto.TLChannelsDeleteChannel) (*mtproto.Updates, error) {
	chatId := inputChannelToChatId(in.GetChannel())
	_, err := c.svcCtx.Dao.ChatClient.Client().ChatDeleteChat(c.ctx, &chatpb.TLChatDeleteChat{ChatId: chatId, OperatorId: c.MD.UserId})
	if err != nil {
		c.Logger.Errorf("channels.deleteChannel - error: %v", err)
		return nil, err
	}
	return mtproto.MakeTLUpdates(&mtproto.Updates{}).To_Updates(), nil
}
