export def chart [ticker:string, ago:duration, --interval:duration = 5min] {
  let base_url = $"https://query1.finance.yahoo.com/v8/finance/chart/($ticker)"

  let period1 = ((date now) - $ago) | into int | $in / 1000000000 | math floor
  let period2 = date now | into int | $in / 1000000000 | math floor
  let interval = $"($interval)" | str substring 0..-3

  let res = http get -ef $"($base_url)?period1=($period1)&period2=($period2)&interval=($interval)&includePrePost=true&events=div%7Csplit%7Cearn&lang=en-US&region=US&source=cosaic"

  try {

    if $res.status >= 400 and $res.status < 500 {
      print "Invalid request:"
      $res.body.chart.error | table -e | print
      return
    }

    $res.body
    | get chart.result.0
    | update meta {reject -o validRanges tradingPeriods currentTradingPeriod}
    | update timestamp {each {$in * 1000000000 | into datetime}}
    | update indicators {|it|
      let indicators = $in.quote.0

      $indicators.low
      | zip $indicators.high
      | zip $indicators.volume
      | zip $indicators.open
      | zip $indicators.close
      | zip $it.timestamp
      | each {
        update 0 {flatten | flatten | flatten} | flatten
        | { date: $in.5, low: $in.0, high: $in.1, volume: $in.2, open: $in.3, close: $in.4,  }
      }
      | where volume != 0
      | compact -e volume
      | update date {format date "%Y-%m-%d %H:%M"}
    }
    | reject timestamp
  } catch {|e|
    print "Cannot process data" $e
    $res | table -e | print
  }
}
