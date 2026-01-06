use request_stock.nu 

export def main [] {
  mut pages = [""]

  mut current_page = 0

  mut current_stock = request_stock run
  mut next_page = $current_stock.next_page
  mut max_page = $current_stock.items | length

  render_page $current_page $max_page $current_stock

  loop {
    match (input listen) {
      {key_type:char, code:c, modifiers: ["keymodifiers(control)"]}
      | {key_type:char, code:q} => {
        break
      },
      {key_type:char, code:l} | {key_type:other, code:right} => {
        $current_page = $current_page + ($current_stock.items | length) 

        $pages = $pages | append $next_page
        $current_stock = request_stock run $next_page
        $next_page = $current_stock.next_page

        $max_page = [$max_page ($current_page + ($current_stock.items | length))] | math max

        render_page $current_page $max_page $current_stock
      }

      {key_type:char, code:h} | {key_type:other, code:left} => {
        render_page $current_page $max_page $current_stock
        print "TODO"
      }
    }
  }
}

def render_page [current_page:int, max_page:int, stock:record] {
  clear
  print $"Next page: ($stock.next_page)"

  $stock.items
  | update time {into datetime}
  | table --index false | print

  print $"($current_page) / ($max_page)"
}
