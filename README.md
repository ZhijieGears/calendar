# calendar

历法换算与日期计算。每个操作收一批值（最多 1000 个），按顺序给出每个值的结果：`valid`、发现的问题 `problems` 与算出的内容。值用不了是正常的结果，不是错误；错误只用于整个请求无法处理的情况。`problems` 的取值随操作增多，调用方遇到不认识的值，按“因别的原因用不了”处理。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：[`tests/cases/`](tests/cases/)；用例与表依据的公开资料：[`tests/sources/`](tests/sources/)。
- 参照的输出（launchpad `docs/platform/gears.md` 2.4 节）存在 `tests/sources/` 的子目录里，每个文件开头的 `reference` 写明参照、版本、运行时与调用方式，`sources_test.go` 逐条与 Gear 比；契约有意不同的逐条写明原因，列出的不同不再存在或没有对上都报错：
  - [`icu4c/`](tests/sources/icu4c/)：ICU 78.3（Node.js 24.21.0 的 `Intl.DateTimeFormat`）的日本年号与埃塞俄比亚历（隔一段日子取一天），日期文本的写法（每个写的用例）与它为每个读的用例的日期写出的文本。
  - [`convertdate/`](tests/sources/convertdate/)：convertdate 2.5.1 的希伯来历（0001–9999 年）与波斯历（1206–1498 AP）。
  - [`vacanza-holidays/cn.json`](tests/sources/vacanza-holidays/cn.json)：vacanza/holidays 0.110 的中国假日与调休上班日（2001–2026 年），逐日比工作日。
  - [`icalendar/parse-icalendar.json`](tests/sources/icalendar/parse-icalendar.json)：icalendar 7.3.2 的 jCal。
  - [`python-zoneinfo/convert-time-zone.json`](tests/sources/python-zoneinfo/convert-time-zone.json)：Python zoneinfo（tzdata 2026.3）的时区换算。
  - [`python-dateutil/expand-recurrence.json`](tests/sources/python-dateutil/expand-recurrence.json)：python-dateutil 4.0.0 的重复规则展开。
  - [`icu4j/`](tests/sources/icu4j/)：ICU4J 78.3（OpenJDK 25）按模式与格式写的公历文本（每个写的用例，与 642 个语言区域的全量比对）和严格模式读的结果；生成它们的程序是同一目录的 `Reference.java`。
  - [`cpython/parse-date-text-iso.json`](tests/sources/cpython/parse-date-text-iso.json)：CPython 3.14.4 `datetime.fromisoformat` 读的 ISO 8601（`iso.py` 生成）。
- Go：`github.com/ZhijieGears/calendar`；`calendar.New(dataDir)` 读数据包目录、实现生成的 `gen.Handler`（`calendar.Open(dataDir)` 给出 `http.Handler`），launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。
- 单独运行：`gear-calendar serve --socket PATH` 或 `--port N`；`/healthz`、`/manifest` 与 `Gear-Timeout` 头来自 [gearkit](https://github.com/ZhijieGears/gearkit)。

日期一律是公历（前推公历）的 `YYYY-MM-DD`。别的历法的月份用 CLDR 与 TC39 Temporal 的月份代码：按该历法一年里的顺序 `M01` 至 `M12`，闰月加 `L`（农历闰四月是 `M04L`；希伯来历闰年的亚达一月是 `M05L`，`M06` 是亚达月，闰年里即亚达二月）。

## 历法

`toCalendarDate` 把公历日期换成别的历法，`fromCalendarDate` 反过来，`solarTerms` 给出一年的 24 个节气。各历法与范围：

| 历法 | 依据 | 范围 |
| --- | --- | --- |
| `chinese` 农历 | GB/T 33661-2017 按 UTC+8 编算；表来自香港天文台 1901–2100 年的公历与农历对照表 | 1901-02-19 至 2100-12-30 |
| `dangi` 朝鲜历（韩国的阴历） | 照 ICU 78.3：农历的规则按韩国时间（1912-01-16 起 UTC+9，以前 UTC+8）用天文算法现算；表由 ICU 算出（`tests/sources/icu-dangi-months.txt`） | 1901-02-19 至 2101-01-28（1901–2100 年） |
| `hebrew` 希伯来历 | 算术规则（Calendrical Calculations 第 8 章） | 0001-01-01 至 9999-12-31 |
| `islamic-umalqura` 乌姆库拉历 | 沙特官方的表（R.H. van Gent 整理） | 1356–1500 AH，1937-03-14 至 2077-11-16 |
| `islamic-civil` 伊斯兰表格历 | 30 年 11 闰，纪元 622-07-16（儒略历） | 0622-07-19 至 9999-12-31 |
| `persian` 波斯历 | 伊朗历法机构公布的闰年表 | 1206–1498 AP，1827-03-22 至 2120-03-20 |
| `islamic-tbla` 天文纪元表格历 | 同 `islamic-civil`，纪元早一天（ICU 78） | 0622-07-18 至 9999-12-31 |
| `buddhist` 佛历、`roc` 民国纪年 | 公历的月日，年份加 543 或减 1911 | 0001-01-01 至 9999-12-31 |
| `japanese` 日本年号 | 公历的月日；明治（1873 年起）至令和，年号起始日照 CLDR 48 | 0001-01-01 至 9999-12-31 |
| `coptic` 科普特历、`ethiopic` `ethioaa` 埃塞俄比亚历 | 十二个 30 天的月加第十三个 5 或 6 天的月（Calendrical Calculations 第 4 章） | 0001-01-01 至 9999-12-31 |
| `indian` 印度国定历 | 萨卡纪元，3 月 22 日（公历闰年 21 日）年初（ICU 78） | 0001-01-01 至 9999-12-31 |

结果另带纪元与纪元年（`era`、`era_year`），按 TC39 的 Intl Era and Month Code 提案：日本年号 1873 年以前记为 `ce`，民国前记为 `broc`，埃塞俄比亚纪元前记为 `aa`。换回公历时年份可以给 `year`，也可以给 `era` 与 `era_year`；纪元年不在那个日子的纪元里（平成 31 年 5 月）报 `era`。这几种与 ICU 78.3 在 0001–9999 年每 37 天一个日期上一致（佛历与民国从 1583 年、日本年号从 1873 年起比：ICU 在 1582-10-15 以前用儒略历，1873 年以前用旧年号）。`islamic` 与 `islamic-rgsa` 不做，TC39 提案不收。

范围外的日期返回 `range`：农历与节气只到天文台公布的为止（2100 年农历十二月的长度没有公布），乌姆库拉历与波斯历只到官方的表为止，不外推；朝鲜历只收 1901–2100 年。农历的结果另带干支纪年、生肖、中文的月日（`正月初一`、`闰六月十五`）与当天交的节气；朝鲜历另带干支纪年与生肖。

朝鲜历在 1901–2050 年与 `chunghha/go-klc` 的表（说是照韩国天文研究院 KASI 的历表）只有一个月不同：2017 年二月初一，ICU 是 2 月 27 日，表是 2 月 26 日（那次朔在韩国时间午夜前后，ICU 的日月位置是近似的）。这里照 ICU；KASI 的历表还没有直接核对过，它是可以用来核对的来源。

香港天文台与按天文算法现算的库只在少数几天上不同（2057 年九月初一；1912、1913、1917、1927、1928、1979 年各一个节气），都是朔或交节的时刻在午夜前后；这里一律照香港天文台的表；紫金山天文台（GB/T 33661-2017 的起草单位）的《中国天文年历》每年只载当年，网上找不到这些年份的数据，这几天还没有与它核对。

不用模型、基础服务或别的 Gear。数据包有四张表，每张一个包，整张发布（都不到 8 MB，读时映射，用到哪几行才读哪几行）：下面的时区库 `tzdb`、日期文本 `calendar-text`（约 2.2 MB）、假日 `holidays`（约 3.3 MB）与交易所休市日 `trading`（约 0.3 MB）；装了哪几个包由部署决定，没装的只让用到它的操作报 `data_missing`（503）。来源按周期发布的包在元数据与清单里带发布周期（`updates`），版本日期过了这个周期就可能过期，健康检查把它列在 `stale` 里（仍回 200）：`calendar-text` 是 `P6M`（CLDR 每年两个版本），`holidays` 与 `trading` 是 `P2W`（vacanza/holidays 每月第 1、3 个星期二发版，比国务院每年一次的通知、ISO 10383 每月一次的 MIC 表都勤）；IANA 时区库没有固定周期，`tzdb` 不带。`holidays` 另带 `covers`：国务院最后一份通知安排到的那年年底（现在是 2027-12-31）。这个 Gear 的回答不带数据版本，所以也不带 `stale`。表、正则与名字表都不在包初始化时建，而是分成加载单位（`ops/load_units.go`：历法、日期文本、工作日、时区、iCalendar、vCard、三种语言的相对时间，加上四个数据包），默认在启动时加载，gearkit 的 `Config` 设成懒加载时第一次用到才加载；测试在两种方式下都跑。农历、朝鲜历、节气、乌姆库拉历与波斯历的表由 `bench/tables` 从 `tests/sources/` 生成（`ops/*_data.go`），`tests/sources/` 又由它从各家公布的原表生成，原表的网址写在 `bench/tables` 与每个文件的开头；测试按这些原表逐月核对。

## 账期与周期

- `periodOf`：日期所在的周、月、季、半年、年，或财务月、季、半年、年。周一开始的周带 ISO 8601 周号（`2026-W10`），别的日子开始的周没有标签。财务年度从 `fiscal_year_start`（`MM-DD`，日不超过 28）开始，`fiscal_year_named_by` 定 FY2026 是 2026 年开始（日本）还是结束（美国、澳大利亚）的那个年度。
- `addToDate`：加减天、周、月、年或工作日。按月与年从对应日到对应日，到期月没有对应日的取月末（民法典第二百零二条，西班牙民法典第 5 条）；`end_of_month: last_day` 让月末对月末。
- `countBetween`：两个日期之间的天数、工作日数、整月数与整年数，是 `addToDate` 的反运算。

工作日：周末、假日与调休上班日由调用方在请求里传入；`working_days.country`（ISO 3166-1）再加上数据包 `holidays` 里那个国家的放假日与调休上班日（第一次用到一个国家时读出它的行，之后留着），`subdivision`（ISO 3166-2）再加上那个一级行政区自己的。同一天既是假日又在调休上班日里时，按假日。请求不给周末时：给了 country 就用那个国家的周末（一级行政区有自己的周末时用它的，如马来西亚柔佛 MY-01），否则周六、周日。国家的周末照 vacanza/holidays 0.110 逐年取：阿联酋 2021 年以前周五、周六，2022 年起周六、周日；现在的周末当作这个国家的周末，以前不同的那些天折成放假日与上班日（只在数据包覆盖的年份里）。它们由 `bench/tables -weekends` 生成在 `ops/weekends_data.go` 里，是一个常量（启动时不分配），测试核对它与存档的 wheel 生成的一致。请求给了周末就每年都用它，不再折算。数据包覆盖它的行落在的整年，两头没有放假日的年份由一行 `covered` 补上（乌克兰 2022 年起战时状态不放假，布韦岛等三个无人岛没有假日），工作日的加减与计数跨出这些年份时报 `range`；数据包里没有的国家、不属于这个国家的行政区、只给行政区不给国家，都是无效的请求（400）。

交易日：再给 `working_days.market`（交易所的 ISO 10383 MIC，要同时给 `country`、不能给 `subdivision`），工作日就是这个交易所的交易日：数据包 `trading` 里它的休市日代替国家的假日，半日市算交易日（包里有，这次不加用到它的运算），周末是国家的（请求不给时）。交易日不等于工作日：中国的交易所在调休上班的周末也休市。不在包里的 MIC、MIC 不属于给的国家，是无效的请求（400）。N 个工作日后不算当天，第 0 个是当天或其后第一个工作日；往前数是对称的。

假日数据包每个国家取最权威的来源，来源记在 `candidates.yaml` 的 `data_sources`：
- 中国：国务院（办公厅）每年的放假通知，转录在 [`data/holidays_cn.go`](data/holidays_cn.go)，每条注明文号；构建时核对存档的每份通知里有这个文号。2001 年元旦照《全国年节及纪念日放假办法》（国务院令第270号），2001–2027 年。2000 年的放假通知网上没有公布（中国政府网与国务院公报都查不到），所以从 2001 年开始；2003 年因非典调整“五一”的通知网上也没有，照原来的〔2002〕27号。与 vacanza/holidays 0.110 的中国表核对过，只有 2020-02-01 不同：延长春节假期的通知（国办发明电〔2020〕1号）把它改成了放假，vacanza 仍记为上班日。
- 别的 250 个国家与地区：vacanza/holidays 0.110（MIT）的规则在数据构建时展开成表：[`data/vacanza/expand.py`](data/vacanza/expand.py) 由 `python3 -I` 在空目录里运行，读存档在 `sources` 里的 wheel（与它要的 python-dateutil 4.0.0），语言用各国的默认语言。年份从 2000 年（或它的起始年，或它对之前的年份发警告、数据不全时的下一年，如印度 2001）到取得来源那年 + 2；一级行政区只收 ISO 3166-2 的代码，它另给的城市、学区与语言区（23 个，记在 `candidates.yaml`）不收。

交易所的数据包（`trading`，40 个国家的交易所，每行带交易所与国家）也从 vacanza/holidays 0.110 的金融市场展开，交易所归哪个国家照 ISO 10383 的 MIC 表（CSV 存档在 `data/trading/sources`）；它给的不是交易所的代码（XECB、ENX、XFED、XSIF）不收，理由写在 [`data/trading.go`](data/trading.go)。

## 重复规则与班次

- `expandRecurrence`：展开一组 iCalendar 的重复规则（RFC 5545 的 `DTSTART`、`RRULE`、`RDATE`、`EXDATE` 内容行），照 RFC 5545 第 3.3.10 节自己展开（`ops/rrule.go`）；RFC 不许的组合（`COUNT` 与 `UNTIL` 同给、`BYWEEKNO` 不配 `YEARLY` 等）报 `rule`。带 `TZID` 的按当地时间展开：每周一 10:00 跨过夏令时还是 10:00；当天不存在的时刻往后挪一个跳变的长度，出现两次的取第一次（RFC 5545 第 3.3.5 节）。`DTSTART` 总是第一次，也计入 `COUNT`。`from`、`to` 是 `DTSTART` 时区里的当地时间；最多给 `limit` 个，还有更多时 `more` 为真。
- `expandShifts`：一个循环的班次代码（`D`、`N`、空串……由调用方定）从锚定日起排到每一天，锚定日以前也按同一个循环倒推。

## 日期文本

- `formatCalendarDate`：公历日期按一个语言区域（BCP 47）的 full、long、medium 或 short 格式写成某个历法的日期文本，如 `2026丙午年十月廿七`、`令和元年5月1日`、`כ״ה בכסלו תשפ״ז`。
- `parseCalendarDate`：读回这样的文本，给出历法的年、纪元、月份代码、日与公历日期，并注明是哪种格式。名字不分大小写，任何空白相当，文字方向标记可有可无。年份定不下来的不猜，报 `incomplete`：两位数的年、只有干支的农历年，以及两种格式读成不同日子的文本（ca 的 `5/5/16 AM` 在 medium 是 16 年，在 short 是不知世纪的两位年）。
- `formatDateText`：公历的日期、日期时间或时间（可带 UTC 偏移）按一个格式写成文本：LDML 模式（UTS #35 第 4 部分的字段表，`dd/MM/yyyy`、`EEEE, d 'de' MMMM 'de' y`、`yyyy-MM-dd'T'HH:mm:ssXXX`）、语言区域的 `full`/`long`/`medium`/`short`，或 `iso8601`。支持的字段与每种长度写什么列在契约的 `DateTextFormat`；时区名（z、v、V）、灵活的时段（b、B）不做，是无效的请求。
- `parseDateText`：按一组格式读文本，给出 ISO 8601 的 `date`、`time`、`offset` 与读出它的格式。读法（契约里逐条写明）：相邻的数字字段（`yyyyMMdd`）按字母数切位数，第一个读剩下的；别的数字字段有几位读几位（`dd` 也读 `5`）；名字不分大小写，缩写与全称都读；两位年按请求的 `two_digit_year_start` 定世纪，不给就报 `incomplete`；几种格式读成不同的答案报 `incomplete`（`03/04/2026` 配 `dd/MM/yyyy` 与 `MM/dd/yyyy`）；星期、季度这类与日期不符报 `conflict`，日期不存在报 `day`；都读不了报 `pattern`，`mismatch` 给出读得最远的格式停在第几个字符、缺的是文字、数字、名字、符号，还是数超出范围或多了文字。`iso8601` 读 ISO 8601-1:2019 的日历日期、序数日期与周日期，基本与扩展两种形式。

格式、月名、星期、纪元、干支与数字都来自数据包 `calendar-text`。它由 `data/` 的配方从 cldr-json 48.0.0 的 npm 包（Unicode License v3）构建：非公历的 14 种历法只留格式用到的名字；公历（`cldr-dates-full`）留全部名字、季度、上下午、周规则与本地化 GMT 格式，因为模式可以写任何字段；766 个语言区域，整张一个包（约 2.2 MB）。没有装这个包时这两个操作报 `data_missing`（503）；CLDR 没有的语言回退到 root。`locale` 不合 BCP 47 的形状（2 至 8 个字母的语言子标签，之后是 `-` 或 `_` 隔开的 1 至 8 个字母或数字）是无效的请求（400）。语言区域照 UTS #35 第 1 部分第 4.4 节回退：先补全可能的子标签，再找父区域，最后是 root（`zh-TW` 用 `zh-Hant`，`xx` 用 root）；扩展与变体不读。算法数字照 CLDR RBNF 自己写，包括希伯来字母数字（5001–5999 年省去千位，与 ICU 一样）、农历的日（`初一`、`廿七`）、日本的元年与小写罗马数字。

与 ICU 78.3 比对过：641 个 ICU 也有的语言区域 × 14 种历法 × 4 种格式 × 12 或 13 个日期，写出的文字全部相同；ICU 写的文字，除了年份定不下来的，都能读回原来的日子。只有两处不同：
- 乌姆库拉历在 ICU 的表与这里不同的日子，文字也不同。
- zh-Hans-HK、zh-Hans-MO、zh-Hans-SG 的科普特历与埃塞俄比亚历 short：CLDR 自己按该语言区域的 generic 格式解析，ICU 取 zh 的；这里照 CLDR。

日本历从 1873 年起写，与日本年号的范围一样。

公历的文本与 ICU4J 78.3 比对过：用例里每个字段的每种长度（16 个语言区域）、60 个语言区域的四种格式与带字面文字的模式全部相同；642 个 ICU4J 也有的语言区域的四种格式、全部月名、星期、季度、纪元、上下午与 GMT 格式，只有 ko、ps 的 `a` 与 `aaaaa` 不同：cldr-json 把这两种语言没有的缩写与窄写的上下午解析成 root 的 AM、PM，ICU4J 用它们的全称（오전），这里照 CLDR。本地化 GMT 格式的 0 照 ICU 写成 `GMT+0`，不用 gmtZeroFormat。ICU4J 写的四种格式都能读回原来的日子；严格模式的 ICU4J 读不了而这里读的有四处，都是契约有意放宽的（相邻字段的第一个读剩下的位数、格式里的空格、窄写的名字、纪元的全称）。ISO 8601 与 CPython 的 `fromisoformat` 比对，不同的写在 `sources_date_text_test.go`。

## 时区

`convertTimeZone` 把一批日期时间换成 `to` 时区的当地时间。值可以是 RFC 5545 的写法（`19980119T020000`）或 ISO 8601 的扩展写法（`1998-01-19T02:00:00`）；带 `Z` 或 UTC 偏移（`+01:00`，只用扩展写法）的是一个确定的时刻，不带的是 `from` 时区的当地时间。结果给出 UTC 的时刻、`to` 的当地时间、偏移、时区库的缩写与是否算夏令时。`from` 里不存在的当地时刻（拨快时跳过的）按跳变前的偏移读，结果往后挪一个跳变的长度；出现两次的（拨慢时重复的）取第一次；两者都照 RFC 5545 第 3.3.5 节，`adjusted` 写明是 `gap` 还是 `overlap`。响应的 `release` 是所用时区库的版本（如 `2026f`）。

时区名都从数据包 `tzdb` 解析，`expandRecurrence` 的 `TZID` 与 `resolveRelativeTime` 的 `time_zone` 也一样；没有装数据包时这三个操作报 `data_missing`（503）。`tzdb` 由 `data/` 的配方从 IANA 时区库的最新版（`tzdata-latest.tar.gz`，公有领域）构建：`data/tz` 用 Go 把源文件编成每个时区与别名一份 TZif（RFC 8536），做法照 Go 自带的 zoneinfo（含 `backzone`，按 `zone.tab` 取舍），与 Go 1.27.4 带的 2026c 在 1800–2200 年的每个跳变上一致（`data/tz` 的测试）。不调用 zic：zic 各版本写出的字节不同，CI 重建时校验和会对不上。

## iCalendar 与 vCard

- `parseICalendar`、`generateICalendar`：iCalendar（RFC 5545）与 jCal（RFC 7265）互转。一个值是一段 iCalendar 流，可以有几个 `VCALENDAR`，结果是 jCal 对象的列表；反过来一个值是 jCal 对象的列表，结果是一段 CRLF 换行、75 个八位组折行的 iCalendar。
- `parseVCard`、`generateVCard`：vCard（RFC 6350）与 jCard（RFC 7095）互转，写法同上。

属性与参数保持原来的顺序。值按属性的默认类型（RFC 5545、RFC 7986、RFC 6350）或 `VALUE` 参数换成 jCal、jCard 的形式；不认识的属性是 `unknown`，原样保留。值不合它的类型时，照 RFC 7265 与 RFC 7095 第 5.1 节对不认识的类型的做法，记为 `unknown`、保留原文，写回时不加 `VALUE`（例如 RFC 5545 第 4 节的 `TRIGGER:19980403T120000Z` 少了第 3.8.6.3 节要求的 `VALUE=DATE-TIME`）；只有一个只给日期、没写 `VALUE=DATE` 的 `DTSTART`（RFC 7265 附录 B.1 就是这样写的）按日期读，写回时补上 `VALUE=DATE`。jCal、jCard 里值不合它的类型时报 `value`。RFC 5545 第 3 节与 RFC 6350 第 5、6 节印出的每个内容行都能读、写回、再读不变（`tests/sources/`），只有 RFC 6350 第 5.4 节的 `PHOTO;ALTID=1;data:image/jp2;base64,...` 把冒号印成了分号，读不了。RFC 7265 与 RFC 7095 印出的几个例子与它们自己的规则不一致，用例照规则，差别写在用例文件的说明里。

## 相对时间

`resolveRelativeTime` 把“下周三”“月底前”“mañana a las 10”“in 2 hours”这类说法按调用方给的参照时刻（`reference`，`time_zone` 里的当地时间）与语言（`zh`、`es`、`en`）换成含两端的一段：一天或几天写日期，一个时刻写带 UTC 偏移的时间。读哪些说法、每种怎样算写在契约里；读不了的报 `expression`，不猜。周默认从周一开始，可用 `week_start` 改。

每个功能做到了哪一步、依据哪些资料、比过哪些候选、选了哪个：[`candidates.yaml`](candidates.yaml)。

## 性能目标

服务的需求：launchpad 在同一进程里调，用在表单、报表与成批导入上，一次请求最多 1000 个值，要求与界面的一次往返相比可以忽略。

- 每个值的耗时 2 µs 以内，一次 1000 个值的请求 2 ms 以内；
- 每个值分配的内存 1 KiB 以内（节气一次给出 24 个日期，4 KiB 以内）；
- 常驻内存：除基线以外 384 KiB 以内。

常驻内存的基线是 `bench/footprint/baseline`：只带 Go 运行时与生成代码 `gen` 的程序，约 768 KiB（三次 785 648–791 336 B），其中 ogen 生成的服务端带进来的 `dlclark/regexp2` 的表约 137 KiB。这一份用 ogen 的 Gear 都有，这个 Gear 改不了，所以目标只管基线以外的部分。给 384 KiB 的理由是：launchpad 在一个进程里装几十个 Gear，每个几百 KiB 加起来在 10 MB 上下，与一个服务进程相比可以忽略；而这个 Gear 有几项必需的常驻开销。按提交 fbc34a7 里 `bench/heapprof` 的剖析，各种语言都用到时，开销是：
- 三种语言的相对时间文法编译出的正则，约 190 KiB；每种语言第一次用到时才编译，只用一种语言时约 40–100 KiB；
- 历法的表与其他包级数据，约 42 KiB；
- 西班牙语去重音用的 `x/text` 的表，约 18 KiB；
- iCalendar 与 vCard 的转义表和 JSON 的类型缓存，约 35 KiB。


量到的结果（性能电源模式，每次两轮）。前两次用 gearbench v0.4.0，另一个会话的程序都在占用核：第一次 4.1–4.6 个，第二次 2.1 与 4.4 个；第三次用 v0.7.0，约 1.2 个。机器有负载，两轮之间的差别以内都算波动；负载不同的两次之间不直接比快慢。

- 提交 69182e6 量了全部部分（原始输出在 [`bench/results/2026-12-04-69182e6/`](bench/results/2026-12-04-69182e6/)）：五种历法每个值 0.24–0.40 µs；自然周期、财务期、按月与年加减、工作日、班次日历 0.16–0.58 µs；分配都在 1 KiB 以内。节气一次给 24 个日期，4.3–4.4 µs、2.3 KiB。
- 提交 4dd3257 重新量了相对时间、iCalendar、vCard 与常驻内存（原始输出在 [`bench/results/2026-12-04-4dd3257/`](bench/results/2026-12-04-4dd3257/)），三项改动之后的结果：
  - 相对时间每个值 1.37–1.40 µs、328 B，达到目标（69182e6 时是 2.8–3.0 µs）。原因是热路径上不再做正则替换，也不再每次新建表；每个正则先查它必需的字（例如“点”或“时”、星期几的名字），输入里没有就不跑这个正则。必需字由测试守着（`ops/lazy_regexp_test.go`）。
  - 常驻内存比基线多 330–337 KB（约 323–329 KiB），在 384 KiB 以内。`bench/footprint/own` 调遍每个操作和三种语言，所以这是最多的情况。
  - iCalendar 与 vCard 不按单个值算：每个值是整段 iCalendar 或 vCard，要读成 jCal、jCard 再写回。iCalendar 每段 46–60 µs、约 31 KiB，vCard 16–18 µs、约 10 KiB（69182e6 时是 104 µs 与 52–55 µs，之后转义不再每次重建 `strings.Replacer`）。
- 提交 da3ee1d 量了佛历与民国纪年、日本年号、科普特历、埃塞俄比亚历、印度国定历与天文纪元表格历（原始输出在 [`bench/results/2026-12-05-da3ee1d/`](bench/results/2026-12-05-da3ee1d/)，另一个会话的程序约占 1.1 个核）：每个值 0.19–0.29 µs、48–61 B，达到目标；常驻内存比基线多 345–352 KB，与上一次相当。
- 提交 1643639 量了时区换算、重复规则展开与相对时间（原始输出在 [`bench/results/2026-12-05-1643639/`](bench/results/2026-12-05-1643639/)），时区改从数据包读之后：
  - 时区换算每个值 0.88–0.89 µs、120 B，达到目标。
  - 重复规则展开不按单个值算：每组规则 13.9–14.1 µs、约 12 KiB，一组展开出几十个日期。
  - 相对时间每个值 1.29 µs、328 B，与上一次相当。
  - 常驻内存比基线多 345–347 KB（约 337–339 KiB），在 384 KiB 以内；比上一次多的约 15 KB 是时区换算与缓存的几个时区。
- 提交 4be5872 用 gearbench -quiet 1.5 量了农历、乌姆库拉历、波斯历、自然周期与工作日（原始输出在 [`bench/results/2026-12-06-4be5872/`](bench/results/2026-12-06-4be5872/)，别的程序约占 0.5–0.8 个核），比较见下一节。波斯历当时自己的 0.42–0.43 µs 比三个库（0.24–0.26 µs）慢约 1.7 倍：找年份时从第一年逐年往后找（最多 293 年），改成二分查找（乌姆库拉历同样改了）。
- 提交 7543e2d 用 gearbench 直接量了二分查找之后的乌姆库拉历与波斯历（原始输出在 [`bench/results/2026-12-06-7543e2d/`](bench/results/2026-12-06-7543e2d/)，别的程序约占 0.6–0.7 个核），比较见下一节。
- 提交 9c053aa 量了加载（原始输出在 [`bench/results/2026-12-09-9c053aa/`](bench/results/2026-12-09-9c053aa/)）：全部单位在启动时一起加载 1.10 ms、常驻 0.28 MB；`calendar-text` 加进公历以后单独加载 0.14 ms、约 14 KB（包在 mmap 里，公历的语言区域第一次用到时才解码）。

对比程序在 [`bench/`](bench/)（单独的模块，候选库不进这个 Gear 的依赖）：`bench/cases` 写明每个部分用哪个用例文件里的哪些用例，历法的部分再从 `tests/sources/` 的原表生成每个月的初一与月末；`bench/compare/parts.go` 列出每个部分的候选，每个候选的适配在 `bench/adapt/<候选>`（`Prepare` 在计时之外把用例变成它的输入，计时的只有调用本身；自己的代码不读数据包的在 `own`，读的在 `owndata`）。要比性能的部分（至少两个候选用例全过：农历、乌姆库拉历、波斯历、自然周期、工作日）只列全过的候选，每个有 `bench/footprint/` 里单独的常驻内存程序；别的部分不计时。加载单位的耗时与常驻内存由 `bench/load` 量。都用 devkit 的 `gearbench` 量（每轮把每个候选跑 5 次取中位数，连跑两轮，量完把读数写进 `candidates.yaml`；用法与 `bench/` 的约定见 devkit 的 README）。

## 候选与选择

每个候选先跑同一批输入（用例加上原表的每个月初一与月末），只有全部对的才有资格；合格的里面比实测的耗时、CPU、分配与常驻内存。库的那一份包括 Gear 调它之前要做的解析与转换（读日期、换成月份代码）。

- 农历：用自己的表，约 0.29 µs；唯一也全对的 `Lofanmi/chinese-calendar-golang` 约 1.04 µs，慢约 3.5 倍。`6tail/lunar-go`（约 51 µs，现算）与 `dromara/carbon` 在 2057 年九月初一上与天文台不同；`nosixtools/solarlunar` 没有许可证，不能用。
- 朝鲜历：用自己的表（ICU 78.3 算出），约 0.24 µs，4953 个输入全对；唯一的 Go 库 `chunghha/go-klc` 约 2.5 µs，慢约 10 倍，且只对 3598 个：只到 2050 年，闰月读成平月，结果放在包级变量里不能并发（读数在 [`bench/results/2026-12-05-3420389/`](bench/results/2026-12-05-3420389/)，另一个会话的程序约占 1.25 个核）。
- 节气：用自己的表；两个库都在 6 个年份上差一天，`Lofanmi/chinese-calendar-golang` 还只从 1904 年开始、按机器的本地时区读北京时间的表。
- 乌姆库拉历：用自己的表，0.21 µs；`hablullah/go-hijri` 也全对，0.62 µs，慢约 3 倍。
- 伊斯兰表格历：用自己的代码；`hablullah/go-hijri` 的纪元差 3 天。
- 希伯来历：用自己的代码；`dromara/carbon` 在范围两端换算错，`hebcal/hebcal-go` 是 GPL-2.0。
- 波斯历：用自己的代码，0.20 µs；`mshafiee/jalali`、`jalaali/go-jalaali`、`yaa110/go-persian-calendar` 也全对，0.25–0.26 µs，两轮都比自己的慢约 24–31%，差别超出波动；`dromara/carbon` 约 1.0 µs。
- 自然周期：用自己的代码，与财务期共用；`jinzhu/now` 也全对，约 0.40 µs，两轮都比自己的（约 0.37 µs）慢约 8%，两轮之间的差不到 1%；它也不给标签，周号要用标准库另算。财务期没有库。
- 按月与年加减：用自己的代码；标准库的 `time.AddDate` 会溢出到下个月，`dromara/carbon` 不能月末对月末。
- 工作日：用自己的代码，0.27–0.29 µs；`rickar/cal` 也全对，逐日判断，6.8–7.6 µs，慢约 25 倍。
- 重复规则展开：自己写（`ops/rrule.go`），python-dateutil 当参照。Go 的候选都有错：`teambition/rrule-go` 直接用在 55 个用例上错 8 个（`VALUE=DATE`、出现两次的时刻、`DTSTART` 不计入 `COUNT`），规则的读法也有几处与 RFC 5545 不同、有几种规则死循环，初始化还分配约 50 KB（详见 `candidates.yaml`）；`stephens2424/rrule` 错 19 个，WEEKLY 加 BYSETPOS 死循环。与 rrule-go 在两者读法相同的 3000 条随机规则上做差分测试：`tests/make` 用 rrule-go v1.8.2 展开，写出 `tests/sources/rrule-go-random.txt`，`ops/sources_test.go` 逐条比。换成自己的展开以后还没有量；之前用 rrule-go 展开时约 14 µs，直接调它约 21 µs。
- iCalendar 与 vCard：自己写；没有做 jCal、jCard 的 Go 库，读写内容行的库写回时都会把分隔多个值的逗号转义（`arran4/golang-ical`、`emersion/go-vcard`），`emersion/go-ical` 写不回 RFC 5545 的 VFREEBUSY 例子。这几个库只读进自己的模型再写回，量到的仍比自己的快：iCalendar 上 `emersion/go-ical` 快 2.6–3.1 倍、`arran4/golang-ical` 快 1.6–1.9 倍，vCard 上 `emersion/go-vcard` 快 1.7–1.9 倍；自己的还要生成并读回 jCal、jCard。
- 时区换算：自己判断当地时刻的不存在与重复，约 0.89 µs；直接用标准库 `time` 约 0.58 µs，但在 33 个用例里错 5 个：`time.Date` 在跳变处不保证取哪个时刻（实际不存在的往前挪、出现两次的取第二次），也不报告，时区库又随部署机器而不是数据包。多出的约 0.3 µs 是查跳变前后两天的时区变化，在目标以内。
- 非公历的日期文本：自己写，写约 0.21 µs、读约 1.84 µs。没有 Go 库能按 CLDR 的各语言区域写或读非公历的日期：`go-playground/locales` 与 `goodsign/monday` 只有公历；`blekksprut.net/gengou` 只会写 ja 的一种格式，184 个用例里过 10 个；`dromara/carbon` 的农历与 `yaa110/go-persian-calendar` 各只有一种语言的固定写法；ICU4C 要 cgo 与约 30 MB 的数据。
- 佛历、民国纪年、日本年号、科普特历、埃塞俄比亚历、印度国定历、天文纪元表格历：自己写，约 0.19–0.29 µs。只有两种有 Go 库：`blekksprut.net/gengou` 只给年号文字、不能换回公历，1873 年以前给旧年号，约 0.37 µs；`lgirma/ethiopian-calendar` 只有一种计年，纪元前后算错，约 0.35 µs。
- 非公历的日期文本量了两次（原始输出在 [`bench/results/2026-12-05-ad2c435/`](bench/results/2026-12-05-ad2c435/) 与 [`bench/results/2026-12-05-bf83c45/`](bench/results/2026-12-05-bf83c45/)，另一个会话的程序约占 1.2–1.5 个核）：
  - 提交 ad2c435：写每个值 0.41 µs、79 B；读 3.25–3.56 µs、302 B，超过 2 µs 的目标。剖析显示多出的部分不是读本身必需的：每个可能的读法都要写一遍原文来核对，每次都新建字符串；每个字段每次都要查数字体系、拼键找名字表。
  - 提交 bf83c45 把每个语言区域与历法的格式字段在第一次用到时编译一次（数字体系、各位数字、名字表、闰月前后的文字），写改为追加到复用的缓冲区：写 0.21 µs、29 B，读 1.84 µs、45 B，都达到目标。行为不变：用例与对 ICU 78.3 的全量比对结果都与改之前相同。
  - 常驻内存比基线多 410–416 KB，超过 384 KiB（393 KB）的目标。`bench/footprint/own` 这时还调 5 个语言区域与历法的写和读，每个用到的组合常驻约 13 KB（名字表与编好的格式字段）。放宽目标还是压缩，待维护者决定。
- 公历的日期文本（按模式写、读）：自己写，适配已定，不测。没有别的候选用例全过：写的用例收 LDML 模式的 `razor-1/cldr` 过 390/896（没有纪元，改动结果的首尾，CLDR 47），只有四种格式的 `bep/golocales` 376、`go-playground/locales` 86，别的 Go 库只有英语或少数语言区域的名字（`goodsign/monday` 16）；读的用例最多 24/296。完整的实现（ICU4J、ICU4C 及其 Python、Rust 绑定，java.time）要 JVM 或 C 库，ICU4X 与 `go.expect.digital/intl` 不收任意的模式，globalize、babel、date-fns 要单独的 Node.js 或 Python 服务；ICU4J 当参照。
- ISO 8601（读）：自己写，约 0.41 µs、143 B。`Code-Hex/synchro` 的 iso8601 加一层适配后也全过 17/17（去掉前后的空白、t 与 z 换成大写、只有时间的值另读偏移；它读 24:00，适配拒绝），两轮都慢约 20%（0.49 与 0.56 µs，CPU 0.59 与 0.66 µs），常驻内存少约 12 KB；读数在 [`bench/results/2026-12-09-9c053aa/`](bench/results/2026-12-09-9c053aa/)（性能电源模式，别的程序占 1.82 与 2.87 个核，synchro 两轮的差较大，但不改变结论）。别的 Go 库最多 13/17；CPython 的 `fromisoformat` 当参照。
- 参照与数据的版本：ICU 79.1 与 cldr-json 49.0.0 已经发布，这里的数据包与别的日期文本都是 CLDR 48.0.0，参照用同一份 CLDR 的 ICU 78.3；一个 Gear 只用一个版本的 CLDR，换到 49 照“跟随的上游”一节整体换（重新构建 `calendar-text`、用新的 ICU 重新生成参照），不只换公历这一部分（待办：[issue #3](https://github.com/ZhijieGears/calendar/issues/3)）。
- 相对时间：自己写；`olebedev/when` 读中文时崩溃，`markusmobius/go-dateparser` 三种语言都读不了大部分用例（约 100 µs，常驻多约 4 MiB），另外两个库只有英语。

自己写的部分跟随的上游，与多久对照一次：
- 农历与节气：香港天文台的公历与农历日期对照表；每年看一次有没有修订。朝鲜历：ICU 的 `dangical.cpp`，ICU 出新版本时重新算 `tests/sources/icu-dangi-months.txt` 比对；韩国天文研究院（KASI）的历表找到可以下载的版本时拿来核对。
- 乌姆库拉历：沙特官方的乌姆库拉历表（经 van Gent 的整理）；波斯历：伊朗历法委员会的闰年表（`kabise.txt`）。每年看一次有没有延长或修订。希伯来历、伊斯兰表格历与其余几种是固定的算法，不用跟。
- 纪元与月份代码：TC39 Intl Era and Month Code 提案；日期文本：CLDR（每年两个版本）与 ICU。CLDR 出新版本时重新构建 `calendar-text`、与新的 ICU 重新全量比对（公历用 `tests/sources/icu4j/Reference.java` 重新生成参照），发新的数据版本。ISO 8601 与 RFC 3339：每年看一次勘误。
- 时区：IANA 时区库，每出一版（一年几次）就重新构建 `tzdb`、发新的数据版本。
- 假日：国务院每年的放假通知（通常在年底前公布），公布后转录进 `data/holidays_cn.go`、发新的数据版本；vacanza/holidays（各国的临时假日，每月两版）与 ISO 10383 的 MIC 表（每月一版）每季度看一次新版本（其间包在健康检查里显示可能过期），有变化就更新存档的来源、重新构建 `holidays` 与 `trading`。
- 重复规则、iCalendar 与 vCard：RFC 5545、7265、6350、7095 及其勘误，参照 python-dateutil 与 icalendar；每年看一次勘误与参照的新版本，有变化就补用例。
- 相对时间：没有上游，文法与用例都是自己的。

## 版本

发布打 `vX.Y.Z` 标签。契约按语义化版本：契约有破坏性改动就升主版本。

## 许可证

Apache-2.0。
