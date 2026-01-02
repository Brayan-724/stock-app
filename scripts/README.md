Scripts made for quick testing.

Run script:
```nu
use <script>
<script> run
```

# PREPARE

Load same env vars as backend
```nu
use read-envfile.nu
read-envfile ../backend/.env | load-env
```

# SCRIPTS

**PAGER**: Visual pager for stock list 

**REQUEST STOCK**: Send get request for list of stock
