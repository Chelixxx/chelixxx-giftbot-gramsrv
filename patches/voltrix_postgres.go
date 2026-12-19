package postgres

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"telesrv/internal/domain"
	"telesrv/internal/store/postgres/sqlcgen"
)

type VoltrixStore struct { db sqlcgen.DBTX }

func NewVoltrixStore(db sqlcgen.DBTX) *VoltrixStore { return &VoltrixStore{db: db} }

// ensureWalletTx performs the first-use grant only when no balance row exists.
// The lock and ledger insert are in the same transaction, so concurrent opens
// cannot mint a second VLTR.
func (s *VoltrixStore) ensureWalletTx(ctx context.Context, tx pgx.Tx, userID int64) (string, error) {
	if userID <= 0 { return "", domain.ErrVoltrixAccountInvalid }
	var exists bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE id=$1 AND NOT is_bot AND deleted_at IS NULL AND id<>777000)", userID).Scan(&exists); err != nil {
		return "", fmt.Errorf("check VOLTRIX account: %w", err)
	}
	if !exists { return "", domain.ErrVoltrixAccountInvalid }

	var address string
	err := tx.QueryRow(ctx, `
INSERT INTO public.voltrix_wallets(user_id,wallet_address)
VALUES($1,'vltr_' || upper(replace(gen_random_uuid()::text,'-','')))
ON CONFLICT(user_id) DO NOTHING
RETURNING wallet_address`, userID).Scan(&address)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, "SELECT wallet_address FROM public.voltrix_wallets WHERE user_id=$1", userID).Scan(&address)
	}
	if err != nil { return "", fmt.Errorf("ensure VOLTRIX wallet: %w", err) }
	var status string
	if err := tx.QueryRow(ctx, "SELECT status FROM public.voltrix_wallets WHERE user_id=$1 FOR SHARE", userID).Scan(&status); err != nil {
		return "", fmt.Errorf("read VOLTRIX wallet status: %w", err)
	}
	if status != "active" { return "", domain.ErrVoltrixAccountInvalid }

	var issuanceExists bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM public.voltrix_ledger_entries WHERE user_id=$1 AND entry_type='issuance')", userID).Scan(&issuanceExists); err != nil {
		return "", fmt.Errorf("check VOLTRIX issuance: %w", err)
	}
	initialUnits := int64(0)
	if !issuanceExists { initialUnits = domain.VoltrixUnitsPerToken }
	tag, err := tx.Exec(ctx, `
INSERT INTO public.voltrix_balances(user_id,balance_units,held_units)
VALUES($1,$2,0) ON CONFLICT(user_id) DO NOTHING`, userID, initialUnits)
	if err != nil { return "", fmt.Errorf("ensure VOLTRIX balance: %w", err) }
	if tag.RowsAffected() == 1 && initialUnits > 0 {
		if _, err := tx.Exec(ctx, `
INSERT INTO public.voltrix_ledger_entries(user_id,delta_units,entry_type,memo)
VALUES($1,$2,'issuance','VOLTRA first wallet grant')`, userID, domain.VoltrixUnitsPerToken); err != nil {
			return "", fmt.Errorf("record VOLTRIX first grant: %w", err)
		}
	}
	return address, nil
}

func readVoltrixBalance(ctx context.Context, tx pgx.Tx, userID int64, address string) (domain.VoltrixBalance, error) {
	out := domain.VoltrixBalance{UserID:userID, Address:address}
	if err := tx.QueryRow(ctx, `
SELECT balance_units,held_units,balance_units-held_units
FROM public.voltrix_balances WHERE user_id=$1`, userID).
		Scan(&out.BalanceUnits,&out.HeldUnits,&out.AvailableUnits); err != nil {
		return domain.VoltrixBalance{}, fmt.Errorf("read VOLTRIX balance: %w", err)
	}
	return out,nil
}

func (s *VoltrixStore) Balance(ctx context.Context, userID int64) (out domain.VoltrixBalance, err error) {
	err = withTx(ctx,s.db,"read VOLTRIX balance",func(tx pgx.Tx) error {
		address,e:=s.ensureWalletTx(ctx,tx,userID); if e!=nil{return e}
		out,e=readVoltrixBalance(ctx,tx,userID,address); return e
	})
	return out,err
}

func (s *VoltrixStore) Transfer(ctx context.Context, req domain.VoltrixTransferRequest) (out domain.VoltrixTransferResult, err error) {
	if req.FromUserID<=0 || req.ToUserID<=0 || req.FromUserID==req.ToUserID || req.AmountUnits<=0 || strings.TrimSpace(req.CommandKey)=="" {
		return out,domain.ErrVoltrixAmountInvalid
	}
	if req.CreatedAt.IsZero(){req.CreatedAt=time.Now()}
	err=withTx(ctx,s.db,"transfer VOLTRIX",func(tx pgx.Tx) error {
		if _,e:=tx.Exec(ctx,"SELECT pg_advisory_xact_lock(hashtextextended($1,0))",req.CommandKey);e!=nil{return e}
		var oldFrom,oldTo,oldAmount int64
		var oldMemo,oldID string
		e:=tx.QueryRow(ctx,`SELECT id::text,sender_user_id,recipient_user_id,amount_units,memo
FROM public.voltrix_transfers WHERE idempotency_key=$1`,req.CommandKey).
			Scan(&oldID,&oldFrom,&oldTo,&oldAmount,&oldMemo)
		if e==nil {
			if oldFrom!=req.FromUserID || oldTo!=req.ToUserID || oldAmount!=req.AmountUnits || oldMemo!=req.Memo {return domain.ErrVoltrixIdempotency}
			address,e:=s.ensureWalletTx(ctx,tx,req.FromUserID);if e!=nil{return e}
			bal,e:=readVoltrixBalance(ctx,tx,req.FromUserID,address);if e!=nil{return e}
			out=domain.VoltrixTransferResult{TransferID:oldID,Balance:bal,Duplicate:true};return nil
		}
		if !errors.Is(e,pgx.ErrNoRows){return e}
		fromAddress,e:=s.ensureWalletTx(ctx,tx,req.FromUserID);if e!=nil{return e}
		_,e=s.ensureWalletTx(ctx,tx,req.ToUserID);if e!=nil{return e}
		blocked,e:=NewContactStore(tx).IsBlocked(ctx,req.ToUserID,req.FromUserID)
		if e!=nil{return e}
		if blocked{return domain.ErrVoltrixAccountInvalid}
		ids:=[]int64{req.FromUserID,req.ToUserID};sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]})
		for _,id:=range ids { var locked int64; if e=tx.QueryRow(ctx,"SELECT balance_units FROM public.voltrix_balances WHERE user_id=$1 FOR UPDATE",id).Scan(&locked);e!=nil{return e} }
		var available int64
		if e=tx.QueryRow(ctx,"SELECT balance_units-held_units FROM public.voltrix_balances WHERE user_id=$1",req.FromUserID).Scan(&available);e!=nil{return e}
		if available<req.AmountUnits{return domain.ErrVoltrixInsufficient}
		var transferID string
		if e=tx.QueryRow(ctx,`
INSERT INTO public.voltrix_transfers(idempotency_key,sender_user_id,recipient_user_id,amount_units,memo,created_at)
VALUES($1,$2,$3,$4,$5,$6) RETURNING id::text`,req.CommandKey,req.FromUserID,req.ToUserID,req.AmountUnits,req.Memo,req.CreatedAt).Scan(&transferID);e!=nil{return e}
		if _,e=tx.Exec(ctx,"UPDATE public.voltrix_balances SET balance_units=balance_units-$2,updated_at=now() WHERE user_id=$1",req.FromUserID,req.AmountUnits);e!=nil{return e}
		if _,e=tx.Exec(ctx,"UPDATE public.voltrix_balances SET balance_units=balance_units+$2,updated_at=now() WHERE user_id=$1",req.ToUserID,req.AmountUnits);e!=nil{return e}
		if _,e=tx.Exec(ctx,`
INSERT INTO public.voltrix_ledger_entries(transfer_id,user_id,delta_units,entry_type,memo)
VALUES($1,$2,-$3,'transfer_out',$4),($1,$5,$3,'transfer_in',$4)`,transferID,req.FromUserID,req.AmountUnits,req.Memo,req.ToUserID);e!=nil{return e}
		bal,e:=readVoltrixBalance(ctx,tx,req.FromUserID,fromAddress);if e!=nil{return e}
		out=domain.VoltrixTransferResult{TransferID:transferID,Balance:bal};return nil
	})
	return out,err
}

func (s *VoltrixStore) CreateListing(ctx context.Context, req domain.VoltrixListingRequest) (out domain.VoltrixListing, err error) {
	if req.SellerUserID<=0 || req.AmountUnits<=0 || req.AskStarsMicros<=0 || strings.TrimSpace(req.CommandKey)=="" {return out,domain.ErrVoltrixAmountInvalid}
	if req.CreatedAt.IsZero(){req.CreatedAt=time.Now()}
	err=withTx(ctx,s.db,"create VOLTRIX market listing",func(tx pgx.Tx) error {
		if _,e:=tx.Exec(ctx,"SELECT pg_advisory_xact_lock(hashtextextended($1,0))",req.CommandKey);e!=nil{return e}
		var oldID string; var oldUser,oldAmount,oldRemaining,oldPrice int64;var oldStatus string;var oldCreated time.Time
		e:=tx.QueryRow(ctx,`SELECT id::text,seller_user_id,amount_units,remaining_units,round(ask_stars_per_vltr*1000000)::bigint,status,created_at
FROM public.voltrix_market_listings WHERE command_key=$1`,req.CommandKey).
			Scan(&oldID,&oldUser,&oldAmount,&oldRemaining,&oldPrice,&oldStatus,&oldCreated)
		if e==nil {
			if oldUser!=req.SellerUserID || oldAmount!=req.AmountUnits || oldPrice!=req.AskStarsMicros{return domain.ErrVoltrixIdempotency}
			out=domain.VoltrixListing{ID:oldID,SellerUserID:oldUser,AmountUnits:oldAmount,RemainingUnits:oldRemaining,AskStarsMicros:oldPrice,Status:oldStatus,CreatedAt:oldCreated};return nil
		}
		if !errors.Is(e,pgx.ErrNoRows){return e}
		if _,e=s.ensureWalletTx(ctx,tx,req.SellerUserID);e!=nil{return e}
		var available int64
		if e=tx.QueryRow(ctx,"SELECT balance_units-held_units FROM public.voltrix_balances WHERE user_id=$1 FOR UPDATE",req.SellerUserID).Scan(&available);e!=nil{return e}
		if available<req.AmountUnits{return domain.ErrVoltrixInsufficient}
		if _,e=tx.Exec(ctx,"UPDATE public.voltrix_balances SET held_units=held_units+$2,updated_at=now() WHERE user_id=$1",req.SellerUserID,req.AmountUnits);e!=nil{return e}
		e=tx.QueryRow(ctx,`
INSERT INTO public.voltrix_market_listings(seller_user_id,amount_units,remaining_units,ask_stars_per_vltr,command_key,status,created_at,updated_at)
VALUES($1,$2,$2,$3::numeric/1000000,$4,'active',$5,$5)
RETURNING id::text,seller_user_id,amount_units,remaining_units,round(ask_stars_per_vltr*1000000)::bigint,status,created_at`,req.SellerUserID,req.AmountUnits,req.AskStarsMicros,req.CommandKey,req.CreatedAt).
			Scan(&out.ID,&out.SellerUserID,&out.AmountUnits,&out.RemainingUnits,&out.AskStarsMicros,&out.Status,&out.CreatedAt)
		return e
	})
	return out,err
}

func (s *VoltrixStore) CancelListing(ctx context.Context, userID int64, listingID string) (out domain.VoltrixListing, err error) {
	err=withTx(ctx,s.db,"cancel VOLTRIX market listing",func(tx pgx.Tx) error {
		var remaining int64
		var status string
		e:=tx.QueryRow(ctx,`SELECT id::text,seller_user_id,amount_units,remaining_units,round(ask_stars_per_vltr*1000000)::bigint,status,created_at
FROM public.voltrix_market_listings WHERE id=$1 AND seller_user_id=$2 FOR UPDATE`,listingID,userID).
			Scan(&out.ID,&out.SellerUserID,&out.AmountUnits,&remaining,&out.AskStarsMicros,&status,&out.CreatedAt)
		if errors.Is(e,pgx.ErrNoRows){return domain.ErrVoltrixListingNotFound};if e!=nil{return e}
		if status!="active"{return domain.ErrVoltrixListingNotFound}
		out.RemainingUnits=0;out.Status="cancelled"
		if remaining>0 {
			tag,updateErr:=tx.Exec(ctx,"UPDATE public.voltrix_balances SET held_units=held_units-$2,updated_at=now() WHERE user_id=$1 AND held_units>=$2",userID,remaining)
			if updateErr!=nil{return updateErr}
			if tag.RowsAffected()!=1{return domain.ErrVoltrixInsufficient}
		}
		_,e=tx.Exec(ctx,"UPDATE public.voltrix_market_listings SET remaining_units=0,status='cancelled',updated_at=now() WHERE id=$1",listingID)
		return e
	})
	return out,err
}

func (s *VoltrixStore) Market(ctx context.Context, now time.Time) (out domain.VoltrixMarket, err error) {
	if now.IsZero(){now=time.Now()}
	hourAt:=now.Truncate(time.Hour)
	err=withTx(ctx,s.db,"read VOLTRIX market",func(tx pgx.Tx) error {
		_,e:=tx.Exec(ctx,`
INSERT INTO public.voltrix_market_price_hourly(hour_at,average_ask_stars_per_vltr,active_listing_count,total_listed_units,calculated_at)
SELECT $1,
 COALESCE(ROUND(SUM(ask_stars_per_vltr*remaining_units)/NULLIF(SUM(remaining_units),0),6),0),
 COUNT(*)::integer,COALESCE(SUM(remaining_units),0),now()
FROM public.voltrix_market_listings WHERE status='active' AND remaining_units>0
ON CONFLICT(hour_at) DO NOTHING`,hourAt)
		if e!=nil{return e}
		var avg string
		if e=tx.QueryRow(ctx,`SELECT hour_at,round(average_ask_stars_per_vltr*1000000)::bigint::text,active_listing_count,total_listed_units
FROM public.voltrix_market_price_hourly WHERE hour_at=$1`,hourAt).
			Scan(&out.HourAt,&avg,&out.ActiveListingCount,&out.TotalListedUnits);e!=nil{return e}
		out.AverageAskStarsMicros,_=strconv.ParseInt(avg,10,64)
		rows,e:=tx.Query(ctx,`SELECT id::text,seller_user_id,amount_units,remaining_units,
round(ask_stars_per_vltr*1000000)::bigint,status,created_at
FROM public.voltrix_market_listings WHERE status='active' AND remaining_units>0
ORDER BY ask_stars_per_vltr ASC,created_at ASC LIMIT 50`)
		if e!=nil{return e};defer rows.Close()
		out.Listings=make([]domain.VoltrixListing,0,50)
		for rows.Next(){var item domain.VoltrixListing;if e=rows.Scan(&item.ID,&item.SellerUserID,&item.AmountUnits,&item.RemainingUnits,&item.AskStarsMicros,&item.Status,&item.CreatedAt);e!=nil{return e};out.Listings=append(out.Listings,item)}
		return rows.Err()
	})
	return out,err
}
