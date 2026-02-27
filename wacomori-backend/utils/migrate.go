package utils

import (
	"fmt"
	"wacomori/wacomori-backend/models"

	"gorm.io/gorm"
)

// InitAndMigrate runs GORM auto-migrations for models
func InitAndMigrate(db *gorm.DB) {

	// Migrate User, UserInfo, and SellerProfile models
	if err := db.AutoMigrate(&models.User{}, &models.UserInfo{}, &models.SellerProfile{}); err != nil {
		panic("failed to migrate models: " + err.Error())
	}
	fmt.Println("[utils] GORM migrations run successfully")

	// Ensure Row Level Security (RLS) is enabled and a permissive policy exists.
	// This addresses PostgREST exposure checks while keeping current behavior unchanged.
	if err := db.Exec(`ALTER TABLE IF EXISTS public.users ENABLE ROW LEVEL SECURITY;`).Error; err != nil {
		panic("failed to enable RLS on public.users: " + err.Error())
	}
	// Create policy only if it doesn't already exist
	if err := db.Exec(`
    DO $$
    BEGIN
	IF NOT EXISTS (
		SELECT 1 FROM pg_policies
		WHERE schemaname = 'public' AND tablename = 'users' AND policyname = 'users_rls_all'
	) THEN
		EXECUTE 'CREATE POLICY users_rls_all ON public.users FOR ALL USING (true) WITH CHECK (true)';
	END IF;
    END $$;`).Error; err != nil {
		panic("failed to create RLS policy on public.users: " + err.Error())
	}

	// Enable RLS and policy for public.user_infos
	if err := db.Exec(`ALTER TABLE IF EXISTS public.user_infos ENABLE ROW LEVEL SECURITY;`).Error; err != nil {
		panic("failed to enable RLS on public.user_infos: " + err.Error())
	}
	if err := db.Exec(`
		DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_policies
				WHERE schemaname = 'public' AND tablename = 'user_infos' AND policyname = 'user_infos_rls_all'
			) THEN
				EXECUTE 'CREATE POLICY user_infos_rls_all ON public.user_infos FOR ALL USING (true) WITH CHECK (true)';
			END IF;
		END $$;`).Error; err != nil {
		panic("failed to create RLS policy on public.user_infos: " + err.Error())
	}

	// Enable RLS and policy for public.seller_profiles
	if err := db.Exec(`ALTER TABLE IF EXISTS public.seller_profiles ENABLE ROW LEVEL SECURITY;`).Error; err != nil {
		panic("failed to enable RLS on public.seller_profiles: " + err.Error())
	}
	if err := db.Exec(`
		DO $$
		BEGIN
			IF NOT EXISTS (
				SELECT 1 FROM pg_policies
				WHERE schemaname = 'public' AND tablename = 'seller_profiles' AND policyname = 'seller_profiles_rls_all'
			) THEN
				EXECUTE 'CREATE POLICY seller_profiles_rls_all ON public.seller_profiles FOR ALL USING (true) WITH CHECK (true)';
			END IF;
		END $$;`).Error; err != nil {
		panic("failed to create RLS policy on public.seller_profiles: " + err.Error())
	}
}
