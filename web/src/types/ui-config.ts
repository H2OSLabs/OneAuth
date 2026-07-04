export interface UIAppearance {
    title: string;
    logo_url: string;
    theme_color: string;
    background_image?: string;
}

export interface UIFeatures {
    // Login Page Parameters
    login_methods: ('password' | 'phone' | 'email')[];
    enable_social: boolean;
    default_method: 'password' | 'phone' | 'email';

    // Register Page Parameters
    register_verify_method: 'email' | 'phone' | 'both';
    register_confirm_password: boolean;
    register_require_username: boolean;
    register_require_name: boolean;

    // General Toggles
    show_register_link: boolean;
    show_forgot_password_link: boolean;

    // Legal Links
    terms_url?: string;      // 服务条款链接
    privacy_url?: string;    // 隐私政策链接
}

export interface ClientUIConfig {
    /** CSS 主题名称，对应 config/themes/{theme}.css 文件 */
    theme?: string;
    ui: UIAppearance;
    features: UIFeatures;
}
