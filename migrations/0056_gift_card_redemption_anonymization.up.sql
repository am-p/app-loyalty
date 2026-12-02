-- deploy: expand
ALTER TABLE gift_card_codes
  DROP CONSTRAINT gift_card_codes_check,
  ADD CONSTRAINT gift_card_codes_redemption_check CHECK (
    (redeemed_at IS NULL AND redeemed_by IS NULL AND movement_id IS NULL)
    OR
    (redeemed_at IS NOT NULL AND ((redeemed_by IS NULL) = (movement_id IS NULL)))
  );

CREATE INDEX gift_card_codes_redeemed_by_idx
  ON gift_card_codes(redeemed_by) WHERE redeemed_by IS NOT NULL;
