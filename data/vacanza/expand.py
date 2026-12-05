"""Expand vacanza/holidays rules into date tables for the calendar data build.

EXPAND_MODE=countries|markets EXPAND_LAST=<year> EXPAND_PATH=<wheel dirs, os.pathsep between> python3 -I - < expand.py

Prints one JSON object per line, sorted by code. countries: {"code", "first", "last", "rows": [[date,
subdivision, name, kind]], "skipped": [subdivision], "weekends": {subdivision: [[date, mask]]}}; markets: {"code",
"first", "last", "rows": [[date, name, kind]]}.
"""

import datetime
import json
import os
import sys
import warnings

mode, last = os.environ["EXPAND_MODE"], int(os.environ["EXPAND_LAST"])
sys.path[:0] = os.environ["EXPAND_PATH"].split(os.pathsep)

import holidays  # noqa: E402  (the wheels go on sys.path first)

FIRST = 2000


def days(first, last):
    d, end = datetime.date(first, 1, 1), datetime.date(last, 12, 31)
    while d <= end:
        yield d
        d += datetime.timedelta(days=1)


def clean_years(make, first, last):
    """The years up to last from the first one after the last year the entity warns about, as holidays 0.110 warns
    for years it does not have all holidays of (India's Hindu holidays before 2001)."""
    for y in range(last, first - 1, -1):
        with warnings.catch_warnings(record=True) as w:
            warnings.simplefilter("always")
            make(y)
        if w:
            return y + 1
    return first


def table(h, first, last):
    """Days off (holiday) and weekend days that are working days (workday), as holidays 0.110 is_working_day."""
    out = {}
    for d in days(first, last):
        if d in h:
            out[d.isoformat()] = (h.get(d), "holiday")
        elif h.is_weekend(d) and h.is_working_day(d):
            out[d.isoformat()] = ("", "workday")
    return out


def weekends(h, first, last):
    """The weekend from first to last as periods [start date, mask of weekdays, bit 0 Sunday]: each period keeps
    the weekdays it has seen, and a day whose weekday it has seen otherwise starts the next. holidays 0.110 gives the
    weekend of a day by HolidayBase._get_weekend, which a few countries override to change it over the years (the
    United Arab Emirates from 2022); the others have the fixed weekend attribute."""
    if type(h)._get_weekend is holidays.HolidayBase._get_weekend:
        return [[datetime.date(first, 1, 1).isoformat(), sum(1 << ((w + 1) % 7) for w in h.weekend)]]
    periods, seen = [], {}
    for d in days(first, last):
        w, off = (d.weekday() + 1) % 7, h.is_weekend(d)
        if seen.get(w, off) != off or not periods:
            periods.append([d.isoformat(), 0])
            seen = {}
        seen[w] = off
        periods[-1][1] |= off << w
    return periods


def countries():
    warnings.simplefilter("error")
    for code in sorted(c for c in holidays.list_supported_countries() if len(c) == 2):
        cls = type(holidays.country_holidays(code))
        first, end, lang = max(FIRST, cls.start_year), min(last, cls.end_year), cls.default_language
        first = clean_years(lambda y: holidays.country_holidays(code, years=y, language=lang), first, end)
        years = range(first, end + 1)
        nationwide = holidays.country_holidays(code, years=years, language=lang)
        whole = table(nationwide, first, end)
        rows = [[d, "", n, k] for d, (n, k) in sorted(whole.items())]
        week = {"": weekends(nationwide, first, end)}
        skipped = []
        for sub in cls.subdivisions:
            if not (1 <= len(sub) <= 3 and all("A" <= c <= "Z" or "0" <= c <= "9" for c in sub)):
                skipped.append(sub)
                continue
            local = holidays.country_holidays(code, subdiv=sub, years=years, language=lang)
            part = table(local, first, end)
            rows += [[d, code + "-" + sub, n, k] for d, (n, k) in sorted(part.items()) if whole.get(d) != (n, k)]
            if (w := weekends(local, first, end)) != week[""]:
                week[code + "-" + sub] = w
        rows.sort(key=lambda r: (r[0], r[1]))
        print(json.dumps({"code": code, "first": first, "last": end, "rows": rows, "skipped": skipped, "weekends": week},
                         ensure_ascii=False))


def markets():
    warnings.simplefilter("error")
    seen = set()
    supported = holidays.list_supported_financial()
    for code in sorted(supported):
        cls = getattr(holidays, code)
        for mic in [cls.market] + list(supported[code]):
            if mic in seen:
                continue
            seen.add(mic)
            first, end, lang = max(FIRST, cls.start_year), min(last, cls.end_year), cls.default_language
            first = clean_years(lambda y: holidays.financial_holidays(mic, years=y, language=lang), first, end)
            years = range(first, end + 1)
            closed = holidays.financial_holidays(mic, years=years, language=lang)
            rows = {d.isoformat(): [d.isoformat(), n, "closed"] for d, n in closed.items()}
            if holidays.HALF_DAY in cls.supported_categories:
                half = holidays.financial_holidays(mic, years=years, language=lang, categories=(holidays.HALF_DAY,))
                for d, n in half.items():
                    rows.setdefault(d.isoformat(), [d.isoformat(), n, "half_day"])
            print(json.dumps({"code": mic, "first": first, "last": end, "rows": sorted(rows.values())}, ensure_ascii=False))


countries() if mode == "countries" else markets()
