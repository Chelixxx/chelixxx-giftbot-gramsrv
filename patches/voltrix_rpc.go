package rpc

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/iamxvbaba/td/tg"
	"github.com/iamxvbaba/td/tgerr"
	"telesrv/internal/domain"
)

type voltrixWalletAPI interface {
	VoltrixBalance(context.Context,int64)(domain.VoltrixBalance,error)
	VoltrixTransfer(context.Context,domain.VoltrixTransferRequest)(domain.VoltrixTransferResult,error)
	VoltrixCreateListing(context.Context,domain.VoltrixListingRequest)(domain.VoltrixListing,error)
	VoltrixCancelListing(context.Context,int64,string)(domain.VoltrixListing,error)
	VoltrixMarket(context.Context)(domain.VoltrixMarket,error)
}

type voltrixReply struct {
	OK bool `json:"ok"`
	Type string `json:"type"`
	Error string `json:"error,omitempty"`
	Balance *voltrixBalanceReply `json:"balance,omitempty"`
	Listing *voltrixListingReply `json:"listing,omitempty"`
	Market *voltrixMarketReply `json:"market,omitempty"`
	TransferID string `json:"transfer_id,omitempty"`
}
type voltrixBalanceReply struct {
	UserID int64 `json:"user_id"`
	Address string `json:"address"`
	Balance string `json:"balance"`
	Held string `json:"held"`
	Available string `json:"available"`
}
type voltrixListingReply struct {
	ID string `json:"id"`
	SellerUserID int64 `json:"seller_user_id"`
	Amount string `json:"amount"`
	Remaining string `json:"remaining"`
	AskStars string `json:"ask_stars_per_vltr"`
	Status string `json:"status"`
}
type voltrixMarketReply struct {
	HourAt time.Time `json:"hour_at"`
	AverageAskStars string `json:"average_ask_stars_per_vltr,omitempty"`
	ActiveListings int `json:"active_listings"`
	TotalListed string `json:"total_listed"`
	Listings []voltrixListingReply `json:"listings"`
}

func formatVoltrixUnits(value int64) string {
	if value<0 {value=0}
	return strconv.FormatInt(value/domain.VoltrixUnitsPerToken,10)+"."+leftPad6(value%domain.VoltrixUnitsPerToken)
}
func leftPad6(value int64) string { s:=strconv.FormatInt(value,10); for len(s)<6{s="0"+s};return s }
func formatVoltrixMicros(value int64) string {
	if value<0 {value=0}
	return strconv.FormatInt(value/1_000_000,10)+"."+leftPad6(value%1_000_000)
}
func parseVoltrixFixed(value string) (int64,error) {
	value=strings.TrimSpace(value)
	if value=="" || strings.HasPrefix(value,"-") || strings.HasPrefix(value,"+") {return 0,domain.ErrVoltrixAmountInvalid}
	parts:=strings.Split(value,".")
	if len(parts)>2 || parts[0]=="" {return 0,domain.ErrVoltrixAmountInvalid}
	whole,err:=strconv.ParseInt(parts[0],10,64);if err!=nil || whole<0 {return 0,domain.ErrVoltrixAmountInvalid}
	fraction:="";if len(parts)==2{fraction=parts[1]}
	if len(fraction)>6{return 0,domain.ErrVoltrixAmountInvalid}
	for len(fraction)<6{fraction+="0"}
	var frac int64
	if fraction!=""{frac,err=strconv.ParseInt(fraction,10,64);if err!=nil{return 0,domain.ErrVoltrixAmountInvalid}}
	maxInt:=int64(^uint64(0)>>1)
	if whole>(maxInt-frac)/domain.VoltrixUnitsPerToken{return 0,domain.ErrVoltrixAmountInvalid}
	out:=whole*domain.VoltrixUnitsPerToken+frac
	if out<=0{return 0,domain.ErrVoltrixAmountInvalid}
	return out,nil
}

func (r *Router) tryVoltrixWallet(ctx context.Context, req *tg.MessagesSendMessageRequest) (tg.UpdatesClass,bool,error) {
	if req==nil{return nil,false,nil}
	fields:=strings.Fields(strings.TrimSpace(req.Message))
	if len(fields)==0 || strings.ToLower(strings.SplitN(fields[0],"@",2)[0])!="/voltrix" {return nil,false,nil}
	userID,_,err:=r.currentUserID(ctx)
	if err!=nil || userID<=0{return nil,true,tgerr.New(401,"AUTH_KEY_UNREGISTERED")}
	peer,ok:=r.domainPeerFromInputPeer(userID,req.Peer)
	if !ok || peer.Type!=domain.PeerTypeUser || peer.ID!=userID {return nil,false,nil}
	if req.RandomID==0 || len(req.Message)>1024 || req.ScheduleDate!=0 || req.ScheduleRepeatPeriod!=0 || req.QuickReplyShortcut!=nil {
		return nil,true,tgerr.New(400,"VOLTRIX_REQUEST_INVALID")
	}
	api,ok:=r.deps.Stars.(voltrixWalletAPI)
	if !ok || api==nil{return r.voltrixResponse(userID,voltrixReply{OK:false,Error:"VOLTRIX_UNAVAILABLE"}),true,nil}
	command:="";if len(fields)>1{command=strings.ToLower(fields[1])}
	key:="voltrix:"+strconv.FormatInt(userID,10)+":"+strconv.FormatInt(req.RandomID,10)
	now:=time.Unix(int64(r.clock.Now().Unix()),0)
	var response voltrixReply
	switch command {
	case "balance":
		balance,e:=api.VoltrixBalance(ctx,userID)
		if e!=nil{return r.voltrixErrorResponse(userID,e),true,nil}
		response=voltrixReply{OK:true,Type:"balance",Balance:&voltrixBalanceReply{UserID:balance.UserID,Address:balance.Address,Balance:formatVoltrixUnits(balance.BalanceUnits),Held:formatVoltrixUnits(balance.HeldUnits),Available:formatVoltrixUnits(balance.AvailableUnits)}}
	case "market":
		market,e:=api.VoltrixMarket(ctx);if e!=nil{return r.voltrixErrorResponse(userID,e),true,nil}
		out:=&voltrixMarketReply{HourAt:market.HourAt,ActiveListings:market.ActiveListingCount,TotalListed:formatVoltrixUnits(market.TotalListedUnits),Listings:make([]voltrixListingReply,0,len(market.Listings))}
		if market.ActiveListingCount>0{out.AverageAskStars=formatVoltrixMicros(market.AverageAskStarsMicros)}
		for _,item:=range market.Listings{out.Listings=append(out.Listings,voltrixListingReply{ID:item.ID,SellerUserID:item.SellerUserID,Amount:formatVoltrixUnits(item.AmountUnits),Remaining:formatVoltrixUnits(item.RemainingUnits),AskStars:formatVoltrixMicros(item.AskStarsMicros),Status:item.Status})}
		response=voltrixReply{OK:true,Type:"market",Market:out}
	case "list":
		if len(fields)!=4{return r.voltrixErrorResponse(userID,domain.ErrVoltrixAmountInvalid),true,nil}
		amount,e:=parseVoltrixFixed(fields[2]);if e!=nil{return r.voltrixErrorResponse(userID,e),true,nil}
		ask,e:=parseVoltrixFixed(fields[3]);if e!=nil{return r.voltrixErrorResponse(userID,e),true,nil}
		item,e:=api.VoltrixCreateListing(ctx,domain.VoltrixListingRequest{SellerUserID:userID,AmountUnits:amount,AskStarsMicros:ask,CommandKey:key,CreatedAt:now})
		if e!=nil{return r.voltrixErrorResponse(userID,e),true,nil}
		response=voltrixReply{OK:true,Type:"listing",Listing:&voltrixListingReply{ID:item.ID,SellerUserID:item.SellerUserID,Amount:formatVoltrixUnits(item.AmountUnits),Remaining:formatVoltrixUnits(item.RemainingUnits),AskStars:formatVoltrixMicros(item.AskStarsMicros),Status:item.Status}}
	case "cancel":
		if len(fields)!=3{return r.voltrixErrorResponse(userID,domain.ErrVoltrixListingNotFound),true,nil}
		item,e:=api.VoltrixCancelListing(ctx,userID,fields[2]);if e!=nil{return r.voltrixErrorResponse(userID,e),true,nil}
		response=voltrixReply{OK:true,Type:"listing",Listing:&voltrixListingReply{ID:item.ID,SellerUserID:item.SellerUserID,Amount:formatVoltrixUnits(item.AmountUnits),Remaining:formatVoltrixUnits(item.RemainingUnits),AskStars:formatVoltrixMicros(item.AskStarsMicros),Status:item.Status}}
	case "transfer":
		if len(fields)<4{return r.voltrixErrorResponse(userID,domain.ErrVoltrixAmountInvalid),true,nil}
		recipient,e:=strconv.ParseInt(fields[2],10,64);if e!=nil{return r.voltrixErrorResponse(userID,domain.ErrVoltrixAmountInvalid),true,nil}
		amount,e:=parseVoltrixFixed(fields[3]);if e!=nil{return r.voltrixErrorResponse(userID,e),true,nil}
		memo:="";if len(fields)>4{memo=strings.Join(fields[4:]," ")}
		result,e:=api.VoltrixTransfer(ctx,domain.VoltrixTransferRequest{FromUserID:userID,ToUserID:recipient,AmountUnits:amount,CommandKey:key,Memo:memo,CreatedAt:now})
		if e!=nil{return r.voltrixErrorResponse(userID,e),true,nil}
		response=voltrixReply{OK:true,Type:"transfer",TransferID:result.TransferID,Balance:&voltrixBalanceReply{UserID:result.Balance.UserID,Address:result.Balance.Address,Balance:formatVoltrixUnits(result.Balance.BalanceUnits),Held:formatVoltrixUnits(result.Balance.HeldUnits),Available:formatVoltrixUnits(result.Balance.AvailableUnits)}}
	default:
		response=voltrixReply{OK:false,Error:"UNKNOWN_COMMAND"}
	}
	return r.voltrixResponse(userID,response),true,nil
}

func (r *Router) voltrixErrorResponse(userID int64,err error) tg.UpdatesClass {
	code:="VOLTRIX_INTERNAL"
	switch {
	case errors.Is(err,domain.ErrVoltrixInsufficient):code="INSUFFICIENT_AVAILABLE_BALANCE"
	case errors.Is(err,domain.ErrVoltrixAmountInvalid):code="INVALID_AMOUNT"
	case errors.Is(err,domain.ErrVoltrixListingNotFound):code="LISTING_NOT_FOUND"
	case errors.Is(err,domain.ErrVoltrixIdempotency):code="IDEMPOTENCY_CONFLICT"
	case errors.Is(err,domain.ErrVoltrixAccountInvalid):code="ACCOUNT_INVALID"
	}
	return r.voltrixResponse(userID,voltrixReply{OK:false,Error:code})
}

func (r *Router) voltrixResponse(userID int64,payload voltrixReply) tg.UpdatesClass {
	data,err:=json.Marshal(payload)
	if err!=nil{data=[]byte(`{"ok":false,"error":"SERIALIZATION_FAILED"}`)}
	now:=int(r.clock.Now().Unix())
	// This is an RPC response envelope only: it is not inserted into Saved Messages
	// and does not alter pts or create a chat message.
	message:=&tg.Message{Out:true,ID:1,FromID:&tg.PeerUser{UserID:userID},PeerID:&tg.PeerUser{UserID:userID},Date:now,Message:"__VOLTRIX__"+string(data)}
	return &tg.Updates{Updates:[]tg.UpdateClass{&tg.UpdateNewMessage{Message:message}},Date:now}
}
