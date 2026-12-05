package data

import "net/url"

// cnNotices transcribes the State Council's yearly holiday notices (国务院办公厅关于<year>年部分节假日安排的通知)
// and the notices that changed them, from 2001 on. Each block starts with "notice <file> <document number>": the
// archived copy of the notice (holidaySources) and its number, which the build finds in that copy. A line is a day
// or a range "from..to" (both days included), its kind and the holiday it belongs to: holiday for the days the
// notice gives off (放假), the weekend days inside a range included; workday for the weekend days it makes working
// days (上班). A later block replaces the days an earlier one gave the same holiday in that year (replaces <year>
// <name>). The 2000 notices are not online (zh.wikisource lists the first golden week notice of 2000-09 by date
// only), so the table starts in 2001; 2001-01-01 is New Year's Day of 全国年节及纪念日放假办法 (1999, 国务院令第270号),
// which the 2001 notice, published 2001-01-02, leaves out. 2003 follows 国办发明电〔2002〕27号: the shortened May Day
// holiday of 2003-04 (SARS) was announced at a press conference, and no notice of it is online.
const cnNotices = `
notice cn-1999-measures.pdf 国务院令第270号
2001-01-01 holiday 元旦

notice cn-2001.txt 国办发明电〔2001〕1号
2001-01-24..2001-01-30 holiday 春节
2001-01-20 workday 春节
2001-01-21 workday 春节
2001-05-01..2001-05-07 holiday 劳动节
2001-04-28 workday 劳动节
2001-04-29 workday 劳动节
2001-10-01..2001-10-07 holiday 国庆节
2001-09-29 workday 国庆节
2001-09-30 workday 国庆节

notice cn-2002.txt 国办发明电〔2001〕45号
2002-01-01..2002-01-03 holiday 元旦
2001-12-29 workday 元旦
2001-12-30 workday 元旦
2002-02-12..2002-02-18 holiday 春节
2002-02-09 workday 春节
2002-02-10 workday 春节
2002-05-01..2002-05-07 holiday 劳动节
2002-04-27 workday 劳动节
2002-04-28 workday 劳动节
2002-10-01..2002-10-07 holiday 国庆节
2002-09-28 workday 国庆节
2002-09-29 workday 国庆节

notice cn-2003.txt 国办发明电〔2002〕27号
2003-01-01 holiday 元旦
2003-02-01..2003-02-07 holiday 春节
2003-02-08 workday 春节
2003-02-09 workday 春节
2003-05-01..2003-05-07 holiday 劳动节
2003-04-26 workday 劳动节
2003-04-27 workday 劳动节
2003-10-01..2003-10-07 holiday 国庆节
2003-09-27 workday 国庆节
2003-09-28 workday 国庆节

notice cn-2004.txt 国办发明电〔2003〕53号
2004-01-01 holiday 元旦
2004-01-22..2004-01-28 holiday 春节
2004-01-17 workday 春节
2004-01-18 workday 春节
2004-05-01..2004-05-07 holiday 劳动节
2004-05-08 workday 劳动节
2004-05-09 workday 劳动节
2004-10-01..2004-10-07 holiday 国庆节
2004-10-09 workday 国庆节
2004-10-10 workday 国庆节

notice cn-2005.txt 国办发明电〔2004〕52号
2005-01-01..2005-01-03 holiday 元旦
2005-02-09..2005-02-15 holiday 春节
2005-02-05 workday 春节
2005-02-06 workday 春节
2005-05-01..2005-05-07 holiday 劳动节
2005-04-30 workday 劳动节
2005-05-08 workday 劳动节
2005-10-01..2005-10-07 holiday 国庆节
2005-10-08 workday 国庆节
2005-10-09 workday 国庆节

notice cn-2006.txt 国办发明电〔2005〕35号
2006-01-01..2006-01-03 holiday 元旦
2005-12-31 workday 元旦
2006-01-29..2006-02-04 holiday 春节
2006-01-28 workday 春节
2006-02-05 workday 春节
2006-05-01..2006-05-07 holiday 劳动节
2006-04-29 workday 劳动节
2006-04-30 workday 劳动节
2006-10-01..2006-10-07 holiday 国庆节
2006-09-30 workday 国庆节
2006-10-08 workday 国庆节

notice cn-2007.html 国办发明电〔2006〕49号
2007-01-01..2007-01-03 holiday 元旦
2006-12-30 workday 元旦
2006-12-31 workday 元旦
2007-02-18..2007-02-24 holiday 春节
2007-02-17 workday 春节
2007-02-25 workday 春节
2007-05-01..2007-05-07 holiday 劳动节
2007-04-28 workday 劳动节
2007-04-29 workday 劳动节
2007-10-01..2007-10-07 holiday 国庆节
2007-09-29 workday 国庆节
2007-09-30 workday 国庆节

notice cn-2008.html 国办发明电〔2007〕52号
2007-12-30..2008-01-01 holiday 元旦
2007-12-29 workday 元旦
2008-02-06..2008-02-12 holiday 春节
2008-02-02 workday 春节
2008-02-03 workday 春节
2008-04-04..2008-04-06 holiday 清明节
2008-05-01..2008-05-03 holiday 劳动节
2008-05-04 workday 劳动节
2008-06-07..2008-06-09 holiday 端午节
2008-09-13..2008-09-15 holiday 中秋节
2008-09-29..2008-10-05 holiday 国庆节
2008-09-27 workday 国庆节
2008-09-28 workday 国庆节

notice cn-2009.html 国办发明电〔2008〕42号
2009-01-01..2009-01-03 holiday 元旦
2009-01-04 workday 元旦
2009-01-25..2009-01-31 holiday 春节
2009-01-24 workday 春节
2009-02-01 workday 春节
2009-04-04..2009-04-06 holiday 清明节
2009-05-01..2009-05-03 holiday 劳动节
2009-05-28..2009-05-30 holiday 端午节
2009-05-31 workday 端午节
2009-10-01..2009-10-08 holiday 国庆节、中秋节
2009-09-27 workday 国庆节、中秋节
2009-10-10 workday 国庆节、中秋节

notice cn-2010.html 国办发明电〔2009〕27号
2010-01-01..2010-01-03 holiday 元旦
2010-02-13..2010-02-19 holiday 春节
2010-02-20 workday 春节
2010-02-21 workday 春节
2010-04-03..2010-04-05 holiday 清明节
2010-05-01..2010-05-03 holiday 劳动节
2010-06-14..2010-06-16 holiday 端午节
2010-06-12 workday 端午节
2010-06-13 workday 端午节
2010-09-22..2010-09-24 holiday 中秋节
2010-09-19 workday 中秋节
2010-09-25 workday 中秋节
2010-10-01..2010-10-07 holiday 国庆节
2010-09-26 workday 国庆节
2010-10-09 workday 国庆节

notice cn-2011.html 国办发明电〔2010〕40号
2011-01-01..2011-01-03 holiday 元旦
2011-02-02..2011-02-08 holiday 春节
2011-01-30 workday 春节
2011-02-12 workday 春节
2011-04-03..2011-04-05 holiday 清明节
2011-04-02 workday 清明节
2011-04-30..2011-05-02 holiday 劳动节
2011-06-04..2011-06-06 holiday 端午节
2011-09-10..2011-09-12 holiday 中秋节
2011-10-01..2011-10-07 holiday 国庆节
2011-10-08 workday 国庆节
2011-10-09 workday 国庆节

notice cn-2012.html 国办发明电〔2011〕45号
2012-01-01..2012-01-03 holiday 元旦
2011-12-31 workday 元旦
2012-01-22..2012-01-28 holiday 春节
2012-01-21 workday 春节
2012-01-29 workday 春节
2012-04-02..2012-04-04 holiday 清明节
2012-03-31 workday 清明节
2012-04-01 workday 清明节
2012-04-29..2012-05-01 holiday 劳动节
2012-04-28 workday 劳动节
2012-06-22..2012-06-24 holiday 端午节
2012-09-30..2012-10-07 holiday 中秋节、国庆节
2012-09-29 workday 中秋节、国庆节

notice cn-2013.html 国办发明电〔2012〕33号
2013-01-01..2013-01-03 holiday 元旦
2013-01-05 workday 元旦
2013-01-06 workday 元旦
2013-02-09..2013-02-15 holiday 春节
2013-02-16 workday 春节
2013-02-17 workday 春节
2013-04-04..2013-04-06 holiday 清明节
2013-04-07 workday 清明节
2013-04-29..2013-05-01 holiday 劳动节
2013-04-27 workday 劳动节
2013-04-28 workday 劳动节
2013-06-10..2013-06-12 holiday 端午节
2013-06-08 workday 端午节
2013-06-09 workday 端午节
2013-09-19..2013-09-21 holiday 中秋节
2013-09-22 workday 中秋节
2013-10-01..2013-10-07 holiday 国庆节
2013-09-29 workday 国庆节
2013-10-12 workday 国庆节

notice cn-2014.html 国办发明电〔2013〕28号
2014-01-01 holiday 元旦
2014-01-31..2014-02-06 holiday 春节
2014-01-26 workday 春节
2014-02-08 workday 春节
2014-04-05 holiday 清明节
2014-04-07 holiday 清明节
2014-05-01..2014-05-03 holiday 劳动节
2014-05-04 workday 劳动节
2014-06-02 holiday 端午节
2014-09-08 holiday 中秋节
2014-10-01..2014-10-07 holiday 国庆节
2014-09-28 workday 国庆节
2014-10-11 workday 国庆节

notice cn-2015.html 国办发明电〔2014〕28号
2015-01-01..2015-01-03 holiday 元旦
2015-01-04 workday 元旦
2015-02-18..2015-02-24 holiday 春节
2015-02-15 workday 春节
2015-02-28 workday 春节
2015-04-05 holiday 清明节
2015-04-06 holiday 清明节
2015-05-01 holiday 劳动节
2015-06-20 holiday 端午节
2015-06-22 holiday 端午节
2015-09-27 holiday 中秋节
2015-10-01..2015-10-07 holiday 国庆节
2015-10-10 workday 国庆节

notice cn-2015-victory-day.html 国发明电〔2015〕1号
2015-09-03..2015-09-05 holiday 中国人民抗日战争暨世界反法西斯战争胜利70周年纪念日
2015-09-06 workday 中国人民抗日战争暨世界反法西斯战争胜利70周年纪念日

notice cn-2016.html 国办发明电〔2015〕18号
2016-01-01 holiday 元旦
2016-02-07..2016-02-13 holiday 春节
2016-02-06 workday 春节
2016-02-14 workday 春节
2016-04-04 holiday 清明节
2016-05-01 holiday 劳动节
2016-05-02 holiday 劳动节
2016-06-09..2016-06-11 holiday 端午节
2016-06-12 workday 端午节
2016-09-15..2016-09-17 holiday 中秋节
2016-09-18 workday 中秋节
2016-10-01..2016-10-07 holiday 国庆节
2016-10-08 workday 国庆节
2016-10-09 workday 国庆节

notice cn-2017.html 国办发明电〔2016〕17号
2017-01-01 holiday 元旦
2017-01-02 holiday 元旦
2017-01-27..2017-02-02 holiday 春节
2017-01-22 workday 春节
2017-02-04 workday 春节
2017-04-02..2017-04-04 holiday 清明节
2017-04-01 workday 清明节
2017-05-01 holiday 劳动节
2017-05-28..2017-05-30 holiday 端午节
2017-05-27 workday 端午节
2017-10-01..2017-10-08 holiday 中秋节、国庆节
2017-09-30 workday 中秋节、国庆节

notice cn-2018.html 国办发明电〔2017〕12号
2018-01-01 holiday 元旦
2018-02-15..2018-02-21 holiday 春节
2018-02-11 workday 春节
2018-02-24 workday 春节
2018-04-05..2018-04-07 holiday 清明节
2018-04-08 workday 清明节
2018-04-29..2018-05-01 holiday 劳动节
2018-04-28 workday 劳动节
2018-06-18 holiday 端午节
2018-09-24 holiday 中秋节
2018-10-01..2018-10-07 holiday 国庆节
2018-09-29 workday 国庆节
2018-09-30 workday 国庆节

notice cn-2019.html 国办发明电〔2018〕15号
2018-12-30..2019-01-01 holiday 元旦
2018-12-29 workday 元旦
2019-02-04..2019-02-10 holiday 春节
2019-02-02 workday 春节
2019-02-03 workday 春节
2019-04-05 holiday 清明节
2019-05-01 holiday 劳动节
2019-06-07 holiday 端午节
2019-09-13 holiday 中秋节
2019-10-01..2019-10-07 holiday 国庆节
2019-09-29 workday 国庆节
2019-10-12 workday 国庆节

notice cn-2019-labour-day.html 国办发明电〔2019〕3号
replaces 2019 劳动节
2019-05-01..2019-05-04 holiday 劳动节
2019-04-28 workday 劳动节
2019-05-05 workday 劳动节

notice cn-2020.html 国办发明电〔2019〕16号
2020-01-01 holiday 元旦
2020-01-24..2020-01-30 holiday 春节
2020-01-19 workday 春节
2020-02-01 workday 春节
2020-04-04..2020-04-06 holiday 清明节
2020-05-01..2020-05-05 holiday 劳动节
2020-04-26 workday 劳动节
2020-05-09 workday 劳动节
2020-06-25..2020-06-27 holiday 端午节
2020-06-28 workday 端午节
2020-10-01..2020-10-08 holiday 国庆节、中秋节
2020-09-27 workday 国庆节、中秋节
2020-10-10 workday 国庆节、中秋节

notice cn-2020-spring-festival.html 国办发明电〔2020〕1号
replaces 2020 春节
2020-01-24..2020-02-02 holiday 春节
2020-01-19 workday 春节

notice cn-2021.html 国办发明电〔2020〕27号
2021-01-01..2021-01-03 holiday 元旦
2021-02-11..2021-02-17 holiday 春节
2021-02-07 workday 春节
2021-02-20 workday 春节
2021-04-03..2021-04-05 holiday 清明节
2021-05-01..2021-05-05 holiday 劳动节
2021-04-25 workday 劳动节
2021-05-08 workday 劳动节
2021-06-12..2021-06-14 holiday 端午节
2021-09-19..2021-09-21 holiday 中秋节
2021-09-18 workday 中秋节
2021-10-01..2021-10-07 holiday 国庆节
2021-09-26 workday 国庆节
2021-10-09 workday 国庆节

notice cn-2022.html 国办发明电〔2021〕11号
2022-01-01..2022-01-03 holiday 元旦
2022-01-31..2022-02-06 holiday 春节
2022-01-29 workday 春节
2022-01-30 workday 春节
2022-04-03..2022-04-05 holiday 清明节
2022-04-02 workday 清明节
2022-04-30..2022-05-04 holiday 劳动节
2022-04-24 workday 劳动节
2022-05-07 workday 劳动节
2022-06-03..2022-06-05 holiday 端午节
2022-09-10..2022-09-12 holiday 中秋节
2022-10-01..2022-10-07 holiday 国庆节
2022-10-08 workday 国庆节
2022-10-09 workday 国庆节

notice cn-2023.html 国办发明电〔2022〕16号
2022-12-31..2023-01-02 holiday 元旦
2023-01-21..2023-01-27 holiday 春节
2023-01-28 workday 春节
2023-01-29 workday 春节
2023-04-05 holiday 清明节
2023-04-29..2023-05-03 holiday 劳动节
2023-04-23 workday 劳动节
2023-05-06 workday 劳动节
2023-06-22..2023-06-24 holiday 端午节
2023-06-25 workday 端午节
2023-09-29..2023-10-06 holiday 中秋节、国庆节
2023-10-07 workday 中秋节、国庆节
2023-10-08 workday 中秋节、国庆节

notice cn-2024.html 国办发明电〔2023〕7号
2024-01-01 holiday 元旦
2024-02-10..2024-02-17 holiday 春节
2024-02-04 workday 春节
2024-02-18 workday 春节
2024-04-04..2024-04-06 holiday 清明节
2024-04-07 workday 清明节
2024-05-01..2024-05-05 holiday 劳动节
2024-04-28 workday 劳动节
2024-05-11 workday 劳动节
2024-06-10 holiday 端午节
2024-09-15..2024-09-17 holiday 中秋节
2024-09-14 workday 中秋节
2024-10-01..2024-10-07 holiday 国庆节
2024-09-29 workday 国庆节
2024-10-12 workday 国庆节

notice cn-2025.html 国办发明电〔2024〕12号
2025-01-01 holiday 元旦
2025-01-28..2025-02-04 holiday 春节
2025-01-26 workday 春节
2025-02-08 workday 春节
2025-04-04..2025-04-06 holiday 清明节
2025-05-01..2025-05-05 holiday 劳动节
2025-04-27 workday 劳动节
2025-05-31..2025-06-02 holiday 端午节
2025-10-01..2025-10-08 holiday 国庆节、中秋节
2025-09-28 workday 国庆节、中秋节
2025-10-11 workday 国庆节、中秋节

notice cn-2026.html 国办发明电〔2025〕7号
2026-01-01..2026-01-03 holiday 元旦
2026-01-04 workday 元旦
2026-02-15..2026-02-23 holiday 春节
2026-02-14 workday 春节
2026-02-28 workday 春节
2026-04-04..2026-04-06 holiday 清明节
2026-05-01..2026-05-05 holiday 劳动节
2026-05-09 workday 劳动节
2026-06-19..2026-06-21 holiday 端午节
2026-09-25..2026-09-27 holiday 中秋节
2026-10-01..2026-10-07 holiday 国庆节
2026-09-20 workday 国庆节
2026-10-10 workday 国庆节

notice cn-2027.html 国办发明电〔2026〕10号
2027-01-01..2027-01-03 holiday 元旦
2027-02-05..2027-02-13 holiday 春节
2027-01-31 workday 春节
2027-02-14 workday 春节
2027-04-03..2027-04-05 holiday 清明节
2027-05-01..2027-05-05 holiday 劳动节
2027-05-08 workday 劳动节
2027-06-09 holiday 端午节
2027-09-15 holiday 中秋节
2027-10-01..2027-10-07 holiday 国庆节
2027-09-26 workday 国庆节
2027-10-09 workday 国庆节
`

// cnNoticeURLs gives where each archived notice comes from: the State Council Gazette (国务院公报) and policy
// pages on gov.cn, and for 2001 to 2006, whose notices gov.cn does not carry, their text on zh.wikisource.
var cnNoticeURLs = map[string]string{
	"cn-1999-measures.pdf":         "http://www.gov.cn/gongbao/shuju/1999/gwyb199933.pdf",
	"cn-2001.txt":                  wikisourceRaw("国务院办公厅关于2001年春节、“五一”、“十一”放假安排的通知"),
	"cn-2002.txt":                  wikisourceRaw("国务院办公厅关于2002年部分节假日休息安排的通知"),
	"cn-2003.txt":                  wikisourceRaw("国务院办公厅关于2003年部分节假日休息安排的通知"),
	"cn-2004.txt":                  wikisourceRaw("国务院办公厅关于2004年部分节假日安排的通知"),
	"cn-2005.txt":                  wikisourceRaw("国务院办公厅关于2005年部分节假日安排的通知"),
	"cn-2006.txt":                  wikisourceRaw("国务院办公厅关于2006年部分节假日安排的通知"),
	"cn-2007.html":                 "https://www.gov.cn/gongbao/content/2007/content_503397.htm",
	"cn-2008.html":                 "https://www.gov.cn/gongbao/content/2008/content_859870.htm",
	"cn-2009.html":                 "https://www.gov.cn/gongbao/content/2008/content_1175823.htm",
	"cn-2010.html":                 "https://www.gov.cn/gongbao/content/2009/content_1487011.htm",
	"cn-2011.html":                 "https://www.gov.cn/gongbao/content/2010/content_1765282.htm",
	"cn-2012.html":                 "https://www.gov.cn/gongbao/content/2011/content_2020918.htm",
	"cn-2013.html":                 "https://www.gov.cn/gongbao/content/2012/content_2292057.htm",
	"cn-2014.html":                 "https://www.gov.cn/gongbao/content/2014/content_2561299.htm",
	"cn-2015.html":                 "https://www.gov.cn/gongbao/content/2015/content_2799019.htm",
	"cn-2015-victory-day.html":     "https://www.gov.cn/zhengce/content/2015-05/13/content_9742.htm",
	"cn-2016.html":                 "https://www.gov.cn/gongbao/content/2016/content_2979719.htm",
	"cn-2017.html":                 "https://www.gov.cn/gongbao/content/2016/content_5148793.htm",
	"cn-2018.html":                 "https://www.gov.cn/gongbao/content/2017/content_5248221.htm",
	"cn-2019.html":                 "https://www.gov.cn/gongbao/content/2018/content_5350046.htm",
	"cn-2019-labour-day.html":      "https://www.gov.cn/gongbao/content/2019/content_5380356.htm",
	"cn-2020.html":                 "https://www.gov.cn/gongbao/content/2019/content_5459138.htm",
	"cn-2020-spring-festival.html": "https://www.gov.cn/gongbao/content/2020/content_5477297.htm",
	"cn-2021.html":                 "https://www.gov.cn/gongbao/content/2020/content_5567750.htm",
	"cn-2022.html":                 "https://www.gov.cn/gongbao/content/2021/content_5651728.htm",
	"cn-2023.html":                 "https://www.gov.cn/gongbao/content/2023/content_5736714.htm",
	"cn-2024.html":                 "https://www.gov.cn/gongbao/2023/issue_10806/202311/content_6913823.html",
	"cn-2025.html":                 "https://www.gov.cn/gongbao/2024/issue_11726/202411/content_6989767.html",
	"cn-2026.html":                 "https://www.gov.cn/gongbao/2025/issue_12406/202511/content_7048922.html",
	"cn-2027.html":                 "https://www.gov.cn/zhengce/content/202611/content_7085101.htm",
}

func wikisourceRaw(title string) string {
	return "https://zh.wikisource.org/w/index.php?action=raw&title=" + url.QueryEscape(title)
}
