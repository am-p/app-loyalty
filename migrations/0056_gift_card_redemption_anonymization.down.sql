-- deploy: contract
-- Restoring the older constraint fails if an anonymized redemption exists.
ALTER TABLE gift_card_codes
  DROP CONSTRAINT gift_card_codes_redemption_check,
  ADD CONSTRAINT gift_card_codes_check CHECK (
    (redeemed_at IS NULL AND redeemed_by IS NULL AND movement_id IS NULL)
    OR
    (redeemed_at IS NOT NULL AND redeemed_by IS NOT NULL AND movement_id IS NOT NULL)
  );

DROP INDEX gift_card_codes_redeemed_by_idx;
