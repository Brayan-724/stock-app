export def main [page?:string] : nothing -> record {
  let token = $env.CHALLENGE_AUTH_TOKEN
  let api = $env.CHALLENGE_API

  http get -efH [Authorization $"Bearer ($token)"] $"($api)/list?next_page=($page)" | get body
}

