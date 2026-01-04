# Create cockroach local single-node cluster

```nu
cockroach cert create-ca --certs-dir=certs --ca-key=cets/stock-app/ca.key

cockroach cert create-node localhost (hostname) --certs-dir=certs --ca-key=certs/stock-app/ca.key

cockroach cert create-client root --certs-dir=certs --ca-key=certs/stock-app/ca.key

cockroach start-single-node --certs-dir=certs --listen-addr=localhost:26257 --http-addr=localhost:8888
```

### Used ports

**8080**: Backend API
**8000**: Frontend webui
**8888**: CockroachDB local webui
**26257**: CockroachDB local cluster

### Design

Icons: https://lucide.dev
Font: https://fonts.google.com/specimen/Rubik

- https://developer.apple.com/documentation/technologyoverviews/adopting-liquid-glass
- https://developer.apple.com/videos/play/wwdc2025/356/

<details>
    <summary>IOS Stock app</summary>

    ![](https://help.apple.com/assets/68FABD5B6EF504342600E3E5/68FABD675A41CCC23909151C/en_US/cfe2b21f6e3dbcb4f3972e5d8b9f94a7.png)

    Source: https://support.apple.com/guide/iphone/check-stocks-iph1ac0b1bc/ios

</details>

<details>
    <summary>IOS Map filters</summary>

    ![](https://images.macrumors.com/article-new/2021/07/ios-maps-search-filters.jpg)

    Source: https://www.macrumors.com/how-to/filter-search-results-ios-maps/

</details>


