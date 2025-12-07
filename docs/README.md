# API Dokümantasyonu

Bu klasör, Driver Management System API'sinin Swagger/OpenAPI dokümantasyonunu içerir.

## Swagger Dokümantasyonunu Görüntüleme

### Online Swagger Editor ile:

1. [Swagger Editor](https://editor.swagger.io/) adresine gidin
2. `swagger.yaml` dosyasının içeriğini kopyalayın
3. Swagger Editor'a yapıştırın
4. Sağ tarafta API dokümantasyonunu görüntüleyin

### VS Code ile:

1. VS Code'a [Swagger Viewer](https://marketplace.visualstudio.com/items?itemName=Arjun.swagger-viewer) eklentisini yükleyin
2. `swagger.yaml` dosyasını açın
3. `Shift + Alt + P` tuşlarına basın
4. "Preview Swagger" komutunu seçin

### Docker ile Swagger UI:

```bash
docker run -p 8082:8080 -e SWAGGER_JSON=/docs/swagger.yaml -v ${PWD}/docs:/docs swaggerapi/swagger-ui
```

Tarayıcınızda http://localhost:8082 adresine gidin.

## API Endpoint'leri

### Authentication (Kimlik Doğrulama)
- `POST /api/v1/auth/login` - Kullanıcı girişi (JWT token alır)
- `GET /api/v1/auth/verify` - Token doğrulama

### Drivers (Sürücü Yönetimi)
- `GET /api/v1/drivers` - Tüm sürücüleri listele
- `POST /api/v1/drivers` - Yeni sürücü ekle
- `GET /api/v1/drivers/{id}` - Sürücü detayı
- `PUT /api/v1/drivers/{id}` - Sürücü bilgilerini güncelle
- `DELETE /api/v1/drivers/{id}` - Sürücü sil
- `PATCH /api/v1/drivers/{id}/location` - Sürücü konumunu güncelle
- `POST /api/v1/drivers/nearby` - Yakındaki sürücüleri bul

### Health (Sağlık Kontrolü)
- `GET /health` - Servis durumunu kontrol et

## Örnek Kullanım

### 1. Login ve Token Alma

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "admin123"
  }'
```

Yanıt:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expiresAt": 1701993600
}
```

### 2. Yeni Sürücü Ekleme

```bash
curl -X POST http://localhost:8080/api/v1/drivers \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{
    "firstName": "Mehmet",
    "lastName": "Yılmaz",
    "plate": "34ABC123",
    "taksiType": "Sarı Taksi",
    "carBrand": "Toyota",
    "carModel": "Corolla",
    "lat": 41.0082,
    "lon": 28.9784
  }'
```

### 3. Yakındaki Sürücüleri Bulma

```bash
curl -X POST http://localhost:8080/api/v1/drivers/nearby \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{
    "lat": 41.0082,
    "lon": 28.9784,
    "radius": 6.0
  }'
```

Yanıt:
```json
{
  "count": 2,
  "drivers": [
    {
      "id": "507f1f77bcf86cd799439011",
      "firstName": "Mehmet",
      "lastName": "Yılmaz",
      "plate": "34ABC123",
      "taxiType": "Sarı Taksi",
      "carBrand": "Toyota",
      "carModel": "Corolla",
      "location": {
        "lat": 41.0082,
        "lon": 28.9784
      },
      "distance": 0.5
    }
  ]
}
```

## Notlar

- Tüm driver endpoint'leri JWT authentication gerektirir
- Authentication endpoint'leri herkese açıktır
- Health check endpoint'i herkese açıktır
- Token'lar 24 saat geçerlidir
- Yakındaki sürücüler Haversine formülü ile hesaplanır
- Varsayılan arama yarıçapı 6 km'dir
