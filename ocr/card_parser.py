"""Parse OCR text lines from the front of a Thai national ID card.

Implements card-ocr-camera-portable-spec.md section 6.1 (rejected cards first),
6.3 (13-digit number with checksum) and 6.5 (Thai and English names).
Passport and alien cards (6.4, 6.6) are out of scope for this phase.
"""

from __future__ import annotations

import re
from collections.abc import Iterable
from dataclasses import asdict, dataclass, field

# --- 6.1 rejected cards -----------------------------------------------------------

_REJECT = [
    # "ใบอนุญาตทำงาน" (alien work permit) must not match, so "ใบอนุญาตขับ" is explicit.
    ("DRIVING_LICENCE", re.compile(r"ใบอนุญาตขับ|ขับรถ|ขับขี่|รถยนต์|driving\s*licen[cs]e|licen[cs]e\s*no", re.I)),
    ("STUDENT_CARD", re.compile(r"นักเรียน|นักศึกษา|student", re.I)),
    ("GOVERNMENT_OFFICER_CARD", re.compile(r"เจ้าหน้าที่ของรัฐ|ข้าราชการ|government\s*officer", re.I)),
    ("BANK_CARD", re.compile(r"\bvisa\b|mastercard|debit|credit|ธนาคาร|valid\s*thru", re.I)),
    ("SOCIAL_SECURITY_CARD", re.compile(r"ประกันสังคม|social\s*security", re.I)),
]

_CARD_LIKE = re.compile(
    r"บัตรประจำตัว|ประชาชน|identification|national\s*id|id\s*card|date\s*of\s*birth|เลขประจำตัว", re.I
)


def rejected_type(lines: Iterable[str]) -> str:
    text = "\n".join(lines)
    squashed = re.sub(r"\s+", "", text)
    for kind, pattern in _REJECT:
        if pattern.search(text) or pattern.search(squashed):
            return kind
    return ""


# --- 6.3 national ID number -------------------------------------------------------

_THAI_DIGITS = str.maketrans("๐๑๒๓๔๕๖๗๘๙", "0123456789")
_LOOKALIKE = str.maketrans({"O": "0", "o": "0", "D": "0", "I": "1", "l": "1", "|": "1",
                            "S": "5", "s": "5", "B": "8", "Z": "2", "z": "2", "G": "6"})


def thai_id_valid(digits: str) -> bool:
    if not re.fullmatch(r"\d{13}", digits):
        return False
    total = sum(int(digits[i]) * (13 - i) for i in range(12))
    return (11 - total % 11) % 10 == int(digits[12])


def _numeric_token(token: str) -> str | None:
    """Return the token as digits when at least half of it is digits; else None."""
    token = token.translate(_THAI_DIGITS).replace("-", "").replace(".", "")
    if not token:
        return None
    digits = sum(c.isdigit() for c in token)
    if digits * 2 < len(token):
        return None
    fixed = token.translate(_LOOKALIKE)
    return fixed if fixed.isdigit() else None


def find_id_number(lines: list[str]) -> tuple[str, bool, int]:
    """Return (number, sure, line index) or ("", False, -1).

    sure: consecutive all-digit tokens on one line join to exactly 13 digits with a valid checksum.
    unsure: a valid 13-digit window inside a longer group, or digits pulled from the whole line.
    A number that fails the checksum is never returned.
    """
    unsure: tuple[str, int] | None = None
    for idx, line in enumerate(lines):
        groups: list[str] = []
        current = ""
        for token in line.split():
            num = _numeric_token(token)
            if num is None:
                if current:
                    groups.append(current)
                current = ""
            else:
                current += num
        if current:
            groups.append(current)
        for g in groups:
            if len(g) == 13 and thai_id_valid(g):
                return g, True, idx
            if len(g) > 13 and unsure is None:
                for i in range(len(g) - 12):
                    if thai_id_valid(g[i:i + 13]):
                        unsure = (g[i:i + 13], idx)
                        break
        if unsure is None:
            all_digits = re.sub(r"\D", "", line.translate(_THAI_DIGITS))
            for i in range(max(0, len(all_digits) - 12)):
                window = all_digits[i:i + 13]
                if len(window) == 13 and thai_id_valid(window):
                    unsure = (window, idx)
                    break
    if unsure:
        return unsure[0], False, unsure[1]
    return "", False, -1


# --- 6.5 names --------------------------------------------------------------------

_THAI_TITLES = ["นาย", "นาง", "นางสาว", "น.ส.", "เด็กชาย", "เด็กหญิง", "ด.ช.", "ด.ญ."]
_THAI_CHAR = r"\u0E00-\u0E7F"
_LABEL_TH = re.compile(r"ชื่อตัวและชื่อสกุล|ชื่อตัวและ|ชื่อสกุล|ชื่อ")
_OTHER_LABELS = re.compile(r"เลขประจำตัว|วันเกิด|เกิดวันที่|ที่อยู่|ศาสนา|วันออกบัตร|วันบัตรหมดอายุ|date of birth", re.I)


def _levenshtein(a: str, b: str) -> int:
    prev = list(range(len(b) + 1))
    for i, ca in enumerate(a, 1):
        cur = [i]
        for j, cb in enumerate(b, 1):
            cur.append(min(prev[j] + 1, cur[j - 1] + 1, prev[j - 1] + (ca != cb)))
        prev = cur
    return prev[-1]


def normalize_thai(text: str) -> str:
    text = text.replace("\u0e4d\u0e32", "\u0e33")  # ํ + า -> ำ
    text = re.sub(rf"(?<=[{_THAI_CHAR}]) (?=[\u0E31\u0E34-\u0E3A\u0E47-\u0E4E])", "", text)  # space before a mark
    text = re.sub(r"\bน\s*[.,]?\s*ส\s*[.,]?(?=\s|[ก-ฮ])", "น.ส. ", text)
    text = re.sub(r"\bนส\b", "น.ส.", text)
    return re.sub(r"\s+", " ", text).strip()


def _match_title(word: str) -> str:
    if word in _THAI_TITLES:
        return word
    best = min(_THAI_TITLES, key=lambda t: _levenshtein(word, t))
    return best if _levenshtein(word, best) <= 1 and len(word) >= 2 else ""


def _split_glued_title(word: str) -> tuple[str, str]:
    """Split "นายสมชาย" into ("นาย", "สมชาย"). Longest title first so นางสาว wins over นาง."""
    for t in sorted(_THAI_TITLES, key=len, reverse=True):
        rest = word[len(t):]
        # The rest must start like a word: a consonant or a leading vowel, not a following vowel.
        if word.startswith(t) and len(rest) >= 2 and re.match(r"[ก-ฮเแโใไ]", rest):
            return t, rest
    return "", word


def _thai_words(line: str) -> list[str]:
    line = _LABEL_TH.sub(" ", normalize_thai(line))
    return [w for w in re.findall(rf"[{_THAI_CHAR}.]+", line) if re.search(r"[ก-ฮ]", w)]


def _name_from_words(words: list[str]) -> str:
    if not words:
        return ""
    title = _match_title(words[0])
    rest = words[1:]
    if not title:
        glued, remainder = _split_glued_title(words[0])
        if glued:
            title, rest = glued, [remainder] + words[1:]
        else:
            rest = words  # unreadable title: leave it out, do not guess
    names = [w for w in rest if len(w) >= 2][:2]
    if len(names) < 2:
        return ""
    return " ".join(([title] if title else []) + names)


def find_thai_name(lines: list[str], id_line: int) -> str:
    candidates: list[int] = [i for i, l in enumerate(lines) if re.search(r"ชื่อตัวและ|ชื่อสกุล", l)]
    if id_line >= 0:
        candidates += [i for i in range(id_line + 1, min(id_line + 4, len(lines)))]
    candidates += [i for i, l in enumerate(lines) if any(t in l for t in ("นาย", "นาง", "น.ส.", "เด็ก"))]
    seen: set[int] = set()
    for i in candidates:
        if i in seen or _OTHER_LABELS.search(lines[i]):
            continue
        seen.add(i)
        name = _name_from_words(_thai_words(lines[i]))
        if name:
            return name
    return ""


# "Name" may be glued to its value ("NameMissWilasinee"); the next letter must then be upper case.
_EN_LABEL_NAME = re.compile(r"^\s*(?i:name|nate|narne|nane)(?:\b|(?=[A-Z]))\s*[:.]?\s*")
_EN_LABEL_LAST = re.compile(r"\b(last\s*n[a-z]{2,3}e|lasl\s*n[a-z]{2,3}e|lastname)\b\s*[:.]?\s*", re.I)
_EN_TITLES = {"mr": "Mr.", "mrs": "Mrs.", "miss": "Miss", "ms": "Ms.", "master": "Master",
              # Seen from OCR on real cards: "Mir." and "WR" for "Mr." (spec 6.4 lists WR/R = MR).
              "mir": "Mr.", "wr": "Mr.", "nr": "Mr."}


def _clean_en(value: str) -> str:
    value = re.split(r"[0-9#@/\\|]", value)[0]
    value = re.sub(r"^(Mr|Mrs|Miss|Ms|Master)\.?(?=[A-Z])", r"\1 ", value.strip())
    words = re.findall(r"[A-Za-z][A-Za-z.'-]*", value)
    out = []
    for w in words:
        key = w.rstrip(".").lower()
        out.append(_EN_TITLES.get(key, w.capitalize() if (w.isupper() or w.islower()) else w))
    return " ".join(out)


def find_english_name(lines: list[str]) -> str:
    first = last = ""
    for i, raw in enumerate(lines):
        line = raw.strip()
        m_last = _EN_LABEL_LAST.search(line)
        m_name = _EN_LABEL_NAME.match(line)
        if m_name:
            head = line[m_name.end():]
            if m_last and m_last.start() > m_name.end():  # "Name X Y Last name Z" on one line
                head = line[m_name.end():m_last.start()]
                last = last or _clean_en(line[m_last.end():])
            first = first or _clean_en(head) or (
                _clean_en(lines[i + 1]) if i + 1 < len(lines) and not _EN_LABEL_LAST.search(lines[i + 1]) else "")
        elif m_last:
            last = last or _clean_en(line[m_last.end():]) or (
                _clean_en(lines[i + 1]) if i + 1 < len(lines) else "")
    if not first:
        return ""
    return f"{first} {last}".strip()


# --- 6.5 fix ต/ด and บ/ป by the English name ---------------------------------------

_SWAP = {"ต": "ด", "ด": "ต", "บ": "ป", "ป": "บ"}
_SOUND = {"ต": "t", "ด": "d", "บ": "b", "ป": "p"}


def _initials_skeleton(word: str) -> str:
    """Sound of each syllable-initial ต ด บ ป in a Thai word, in order."""
    out = []
    for i, c in enumerate(word):
        if c in _SOUND and (i == 0 or word[i - 1] in "เแโใไ" or (i + 1 < len(word) and word[i + 1] in "ะาิีึืุูั็่้๊๋ำ")):
            out.append(_SOUND[c])
    return "".join(out)


def _english_skeleton(word: str) -> str:
    return "".join(c for c in word.lower() if c in "tdbp")


def fix_thai_by_english(thai: str, english: str) -> str:
    th = thai.split()
    en = [w for w in english.split() if w.rstrip(".").lower() not in _EN_TITLES]
    th_names = [w for w in th if w not in _THAI_TITLES]
    if len(th_names) != len(en):
        return thai
    fixed = []
    for word, ew in zip(th_names, en):
        target = _english_skeleton(ew)
        best = word
        for i, c in enumerate(word):
            if c not in _SWAP:
                continue
            cand = word[:i] + _SWAP[c] + word[i + 1:]
            if (_levenshtein(_initials_skeleton(cand), target) < _levenshtein(_initials_skeleton(best), target)
                    and _initials_skeleton(cand) != _initials_skeleton(word)):
                best = cand
        fixed.append(best)
    titles = [w for w in th if w in _THAI_TITLES]
    return " ".join(titles + fixed)


# --- entry point ------------------------------------------------------------------

@dataclass
class CardResult:
    card_type: str = "THAI_ID"
    card_no: str = ""
    card_no_sure: bool = False
    full_name: str = ""
    full_name_en: str = ""
    card_like: bool = False
    rejected: str = ""
    lines: list[str] = field(default_factory=list)

    def to_dict(self) -> dict:
        return asdict(self)


def parse_card(lines: list[str]) -> CardResult:
    lines = [l.strip() for l in lines if l and l.strip()]
    result = CardResult(lines=lines)
    result.card_like = bool(_CARD_LIKE.search("\n".join(lines)))
    result.rejected = rejected_type(lines)
    if result.rejected:
        return result
    number, sure, idx = find_id_number(lines)
    if number and number[0] == "0":
        # Starts with 0: an alien card, not accepted in this phase.
        result.card_type = "ALIEN"
        return result
    result.card_no, result.card_no_sure = number, sure
    result.full_name = find_thai_name(lines, idx)
    result.full_name_en = find_english_name(lines)
    if result.full_name and result.full_name_en:
        result.full_name = fix_thai_by_english(result.full_name, result.full_name_en)
    return result
