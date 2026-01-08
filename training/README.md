# DISCARDED

Testing the training process for an algorithm to recommend investments

# Get dataset

Execute `request-yahoo chart` script from `/scripts` folder and save the result as a json in a `dataset.json` file in this folder.
```nu
use ../scripts/request-yahoo.nu;
request-yahoo chart <ticker> 120day --interval 1day | to json | save -f dataset.json
```
