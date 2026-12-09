// Writes the ICU4J 78.3 reference outputs of tests/sources/icu4j (launchpad docs/platform/gears.md section 2.4).
// Run with the icu4j-78.3.jar of Maven Central (sha256 e962c1758d9659ea1e1fbab99c58683f654d304e1126ace19aaabfe39e0edb25):
//   java -cp icu4j-78.3.jar Reference.java format|parse|locales < input.tsv > output.tsv
// format: each line is locale, format, value (contract/openapi.yaml formatDateText); prints the text or ERROR.
// parse: each line is locale, pattern, two-digit year start (or empty), text; prints the date, time and UTC offset
// SimpleDateFormat reads in strict mode, or ERROR and the error index.
// locales: prints the locales ICU4J has data for.
import com.ibm.icu.text.DateFormat;
import com.ibm.icu.text.SimpleDateFormat;
import com.ibm.icu.util.Calendar;
import com.ibm.icu.util.GregorianCalendar;
import com.ibm.icu.util.SimpleTimeZone;
import com.ibm.icu.util.TimeZone;
import com.ibm.icu.util.ULocale;
import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.io.PrintStream;
import java.nio.charset.StandardCharsets;
import java.text.ParsePosition;
import java.util.Date;

public class Reference {
    static ULocale locale(String tag) {
        return ULocale.forLanguageTag(tag.replace('_', '-')).setKeywordValue("calendar", "gregorian");
    }

    static GregorianCalendar calendar(TimeZone tz, ULocale l) {
        GregorianCalendar c = new GregorianCalendar(tz, l);
        c.setGregorianChange(new Date(Long.MIN_VALUE)); // proleptic Gregorian, as the contract
        c.clear();
        return c;
    }

    static String format(String tag, String format, String value) {
        ULocale l = locale(tag);
        String date = "2026-01-01", time = "00:00:00";
        if (value.contains("T")) {
            date = value.substring(0, value.indexOf('T'));
            time = value.substring(value.indexOf('T') + 1);
        } else if (value.contains(":")) {
            time = value;
        } else {
            date = value;
        }
        int offset = 0;
        if (time.endsWith("Z")) {
            time = time.substring(0, time.length() - 1);
        } else if (time.indexOf('+') > 0 || time.indexOf('-') > 0) {
            int at = Math.max(time.indexOf('+'), time.indexOf('-'));
            offset = offsetOf(time.substring(at));
            time = time.substring(0, at);
        }
        TimeZone tz = new SimpleTimeZone(offset * 1000, "Etc/Unknown");
        GregorianCalendar c = calendar(tz, l);
        c.set(Integer.parseInt(date.substring(0, 4)), Integer.parseInt(date.substring(5, 7)) - 1, Integer.parseInt(date.substring(8, 10)));
        c.set(Calendar.HOUR_OF_DAY, Integer.parseInt(time.substring(0, 2)));
        c.set(Calendar.MINUTE, Integer.parseInt(time.substring(3, 5)));
        if (time.length() >= 8) {
            c.set(Calendar.SECOND, Integer.parseInt(time.substring(6, 8)));
        }
        if (time.length() > 9) {
            String f = (time.substring(9) + "000").substring(0, 3);
            c.set(Calendar.MILLISECOND, Integer.parseInt(f));
        }
        DateFormat f;
        switch (format) {
            case "full": f = DateFormat.getDateInstance(DateFormat.FULL, l); break;
            case "long": f = DateFormat.getDateInstance(DateFormat.LONG, l); break;
            case "medium": f = DateFormat.getDateInstance(DateFormat.MEDIUM, l); break;
            case "short": f = DateFormat.getDateInstance(DateFormat.SHORT, l); break;
            default: f = new SimpleDateFormat(format, l);
        }
        f.setCalendar(calendar(tz, l));
        f.setTimeZone(tz);
        return f.format(c.getTime());
    }

    static int offsetOf(String s) {
        int sign = s.charAt(0) == '-' ? -1 : 1;
        int n = Integer.parseInt(s.substring(1, 3)) * 3600 + Integer.parseInt(s.substring(4, 6)) * 60;
        if (s.length() == 9) {
            n += Integer.parseInt(s.substring(7, 9));
        }
        return sign * n;
    }

    static String parse(String tag, String format, String start, String text) {
        ULocale l = locale(tag);
        DateFormat f;
        switch (format) {
            case "full": f = DateFormat.getDateInstance(DateFormat.FULL, l); break;
            case "long": f = DateFormat.getDateInstance(DateFormat.LONG, l); break;
            case "medium": f = DateFormat.getDateInstance(DateFormat.MEDIUM, l); break;
            case "short": f = DateFormat.getDateInstance(DateFormat.SHORT, l); break;
            default: f = new SimpleDateFormat(format, l);
        }
        TimeZone utc = new SimpleTimeZone(0, "Etc/Unknown");
        f.setCalendar(calendar(utc, l));
        f.setTimeZone(utc);
        f.setLenient(false);
        if (!start.isEmpty() && f instanceof SimpleDateFormat) {
            GregorianCalendar s = calendar(utc, l);
            s.set(Integer.parseInt(start), 0, 1);
            ((SimpleDateFormat) f).set2DigitYearStart(s.getTime());
        }
        GregorianCalendar c = calendar(utc, l);
        ParsePosition p = new ParsePosition(0);
        f.parse(text, c, p);
        if (p.getErrorIndex() >= 0 || p.getIndex() != text.length()) {
            return "ERROR\t" + Math.max(p.getErrorIndex(), p.getIndex());
        }
        int off = c.get(Calendar.ZONE_OFFSET) / 1000;
        return String.format("%04d-%02d-%02d\t%02d:%02d:%02d.%03d\t%d", c.get(Calendar.EXTENDED_YEAR), c.get(Calendar.MONTH) + 1,
            c.get(Calendar.DAY_OF_MONTH), c.get(Calendar.HOUR_OF_DAY), c.get(Calendar.MINUTE), c.get(Calendar.SECOND),
            c.get(Calendar.MILLISECOND), off);
    }

    public static void main(String[] args) throws Exception {
        PrintStream out = new PrintStream(System.out, true, StandardCharsets.UTF_8);
        if (args[0].equals("locales")) {
            for (ULocale l : DateFormat.getAvailableULocales()) {
                out.println(l.toLanguageTag());
            }
            return;
        }
        BufferedReader in = new BufferedReader(new InputStreamReader(System.in, StandardCharsets.UTF_8));
        for (String line; (line = in.readLine()) != null; ) {
            String[] f = line.split("\t", -1);
            try {
                out.println(args[0].equals("format") ? format(f[0], f[1], f[2]) : parse(f[0], f[1], f[2], f[3]));
            } catch (Exception e) {
                out.println("ERROR\t" + e.getClass().getSimpleName());
            }
        }
    }
}
