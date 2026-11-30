"""Unit tests for card_parser (spec sections 6.1, 6.3, 6.5).

The ID numbers below are made up: 12 digits plus a computed check digit. They are not real people.
"""

from card_parser import (
    find_english_name,
    find_id_number,
    fix_thai_by_english,
    normalize_thai,
    parse_card,
    thai_id_valid,
)


def make_id(first12: str) -> str:
    total = sum(int(first12[i]) * (13 - i) for i in range(12))
    return first12 + str((11 - total % 11) % 10)


VALID = make_id("110370123456")
SPACED = f"{VALID[0]} {VALID[1:5]} {VALID[5:10]} {VALID[10:12]} {VALID[12]}"


def broken(number: str) -> str:
    return number[:12] + str((int(number[12]) + 1) % 10)


# --- 6.3 ------------------------------------------------------------------------

def test_checksum():
    assert thai_id_valid(VALID)
    assert not thai_id_valid(broken(VALID))
    assert not thai_id_valid("12345")


def test_spaced_number_is_sure():
    assert find_id_number(["เลขประจำตัวประชาชน", SPACED]) == (VALID, True, 1)


def test_bad_checksum_is_never_returned():
    bad = broken(VALID)
    spaced_bad = f"{bad[0]} {bad[1:5]} {bad[5:10]} {bad[10:12]} {bad[12]}"
    assert find_id_number([spaced_bad]) == ("", False, -1)


def test_lookalike_letters_and_thai_digits():
    with_o = SPACED.replace("0", "O", 1)
    assert find_id_number([with_o])[:2] == (VALID, True)
    thai = SPACED.translate(str.maketrans("0123456789", "๐๑๒๓๔๕๖๗๘๙"))
    assert find_id_number([thai])[:2] == (VALID, True)


def test_number_glued_to_text_is_unsure():
    assert find_id_number([f"Number{VALID}Nationa"])[:2] == (VALID, False)


def test_label_noise_is_not_joined():
    # A misread label with trailing digits must not be joined to the real number.
    assert find_id_number([f"a9Us2jnqJs291 {SPACED}"])[:2] == (VALID, True)


# --- 6.1 ------------------------------------------------------------------------

def test_driving_licence_rejected_even_with_valid_number():
    r = parse_card(["ใบอนุญาตขับรถยนต์ส่วนบุคคล", SPACED, "นาย สมชาย ใจดี"])
    assert r.rejected == "DRIVING_LICENCE"
    assert r.card_no == ""


def test_work_permit_is_not_a_driving_licence():
    assert parse_card(["ใบอนุญาตทำงาน", "Work Permit"]).rejected == ""


def test_bank_card_rejected():
    assert parse_card(["VISA", "VALID THRU 12/30"]).rejected == "BANK_CARD"


# --- 6.5 ------------------------------------------------------------------------

def test_thai_name_after_label():
    r = parse_card(["บัตรประจำตัวประชาชน Thai National ID Card", SPACED, "ชื่อตัวและชื่อสกุล นาย สมชาย ใจดี"])
    assert r.card_no == VALID and r.card_no_sure
    assert r.full_name == "นาย สมชาย ใจดี"
    assert r.card_like


def test_thai_name_on_line_after_number_with_glued_title():
    r = parse_card([SPACED, "นายสมชาย ใจดี"])
    assert r.full_name == "นาย สมชาย ใจดี"


def test_nangsao_abbreviation_and_sara_am():
    assert normalize_thai("น ส สมหญิง") == "น.ส. สมหญิง"
    assert normalize_thai("ค\u0e4d\u0e32") == "คำ"
    r = parse_card([SPACED, "น.ส. วิลาสินี ทองคำ"])
    assert r.full_name == "น.ส. วิลาสินี ทองคำ"


def test_unreadable_title_is_left_out():
    r = parse_card([SPACED, "ชื่อตัวและชื่อสกุล xx สมชาย ใจดี"])
    assert r.full_name == "สมชาย ใจดี"


def test_english_name_on_two_lines():
    assert find_english_name(["Name Mr. Somchai", "Last name Jaidee"]) == "Mr. Somchai Jaidee"


def test_english_name_on_one_line_and_glued_title():
    assert find_english_name(["NameMissWilasinee Last name Thongkham"]) == "Miss Wilasinee Thongkham"


def test_english_name_misread_labels_and_upper_case():
    assert find_english_name(["Nate MR. SOMCHAI", "Lasl nane JAIDEE"]) == "Mr. Somchai Jaidee"


def test_english_title_misread_as_mir():
    assert find_english_name(["Name Mir. Pattarapon", "Last name Tritan"]) == "Mr. Pattarapon Tritan"


def test_english_name_only_from_labels():
    assert find_english_name(["Thai National ID Card", "Somchai Jaidee"]) == ""


def test_fix_to_do_by_english():
    assert fix_thai_by_english("นาย สมชาย ขันดี", "Mr. Somchai Khantee") == "นาย สมชาย ขันตี"
    assert fix_thai_by_english("นาย สมชาย ใจดี", "Mr. Somchai Jaidee") == "นาย สมชาย ใจดี"


def test_full_front_of_card():
    lines = [
        "บัตรประจำตัวประชาชน Thai National ID Card",
        "เลขประจำตัวประชาชน",
        SPACED,
        "Identification Number",
        "ชื่อตัวและชื่อสกุล นาย สมชาย ขันดี",
        "Name Mr. Somchai",
        "Last name Khantee",
        "เกิดวันที่ 1 ม.ค. 2530",
    ]
    r = parse_card(lines)
    assert (r.card_no, r.card_no_sure) == (VALID, True)
    assert r.full_name == "นาย สมชาย ขันตี"
    assert r.full_name_en == "Mr. Somchai Khantee"
    assert r.rejected == ""


def test_alien_number_not_accepted():
    alien = make_id("012345678901")
    r = parse_card([f"{alien[0]} {alien[1:5]} {alien[5:10]} {alien[10:12]} {alien[12]}"])
    assert r.card_type == "ALIEN" and r.card_no == ""


def test_not_a_card():
    r = parse_card(["เมนูอาหาร", "ข้าวผัด 50 บาท"])
    assert r.card_no == "" and not r.card_like
