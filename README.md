# Go Fiber & GORM REST API Eğitimi

Bu depo, Go (Golang) programlama dili, Fiber web framework'ü ve GORM kütüphanesi kullanılarak adım adım geliştirilen bir REST API projesini içermektedir. Eğitim ve pratik amacıyla oluşturulmuştur.

## 🚀 Kullanılan Teknolojiler

* **Dil:** Go (Golang)
* **Web Framework:** Fiber
* **ORM:** GORM
* **Veritabanı:** SQLite

## 📌 Proje Adımları ve Özellikler

Eğitim serisine paralel olarak geliştirilen bu projede aşağıdaki konseptler uygulanmıştır:

* Fiber ile temel HTTP sunucusu kurulumu ve yapılandırması.
* GORM kullanılarak veritabanı bağlantısının entegrasyonu.
* JSON veri işleme ve yeni kayıt (Todo) oluşturma (POST metodu).
* HTTP durum kodları (Status Codes), özel hata mesajları ve veri doğrulama (Validator) işlemleri.
* API yanıtlarının (Response) özelleştirilmesi ve verilerin listelenmesi.
* Kayıt getirme, güncelleme ve silme (GET, PUT/PATCH, DELETE) operasyonları.

## 🛠️ Kurulum ve Çalıştırma

Projeyi kendi bilgisayarınızda (local ortamda) çalıştırmak için aşağıdaki adımları izleyebilirsiniz:

1. Repoyu bilgisayarınıza klonlayın:

3. Gerekli Go modüllerini ve bağımlılıkları yükleyin:

  go mod tidy

4. Uygulamayı başlatın:

  go run main.go
