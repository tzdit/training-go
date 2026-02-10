package msg

import "fmt"

func Exciting(msg string) {
	fmt.Printf("%v!\n", msg)
}


INSERT INTO bill (
    user_id,
    payment_type_id,
    service_id,
    clearance_application_id,
    name,
    bill_ref_number,
    control_number,
    bill_amount,
    paid_amount,
    payment_ref_number,
    payment_date,
    payment_status,
    currency,
    is_active,
    created_by,
    created_at
) VALUES (
    1379,
    7,
    141,
    141,
    'Time Extension Permit Fee',
    'RIMS20260209-1695212091',
    '991780031610',
    3675000,
    3675000,
    '156-1769674159846',
    '2026-02-07',
    TRUE,
    'TZS',
    TRUE,
    1379,
    NOW()
);